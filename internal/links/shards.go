package links

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5"

	"github.com/raqolbi/short-links/internal/ring"
)

// Shards divides the links over several databases. The code of a link says in which one it is.
type Shards struct {
	stores map[string]*Store
	plan   atomic.Pointer[plan]
}

type plan struct {
	now    *ring.Ring
	before *ring.Ring // how it was divided until now, as long as links are being moved
}

func NewShards(stores map[string]*Store, r *ring.Ring) *Shards {
	s := &Shards{stores: stores}
	s.plan.Store(&plan{now: r})
	return s
}

func (s *Shards) Add(ctx context.Context, target string, shop int) (string, error) {
	for range 5 {
		code := Random(CodeLength)
		if done, err := s.stores[s.plan.Load().now.Of(code)].put(ctx, code, target, shop); err != nil {
			return "", err
		} else if done {
			return code, nil
		}
	}
	return "", errors.New("add link: no free code after five tries")
}

func (s *Shards) Find(ctx context.Context, code string) (string, error) {
	p := s.plan.Load()
	now := s.stores[p.now.Of(code)]
	target, err := now.Find(ctx, code)
	if !errors.Is(err, ErrUnknown) || p.before == nil {
		return target, err
	}
	if target, err = s.stores[p.before.Of(code)].Find(ctx, code); !errors.Is(err, ErrUnknown) {
		return target, err
	}
	// Not here and not there: it may have been moved between those two questions.
	return now.Find(ctx, code)
}

// Divide changes how the links are divided, and brings every link to its new place. Visitors do not have to wait for that.
func (s *Shards) Divide(ctx context.Context, r *ring.Ring) (moved int, err error) {
	s.plan.Store(&plan{now: r, before: s.plan.Load().now})
	for name, from := range s.stores {
		n, err := s.moveFrom(ctx, name, from, r)
		moved += n
		if err != nil {
			return moved, fmt.Errorf("move from %s: %w", name, err)
		}
	}
	s.plan.Store(&plan{now: r})
	return moved, nil
}

// moveFrom looks at a thousand links at a time, and brings away those that belong somewhere else now.
func (s *Shards) moveFrom(ctx context.Context, name string, from *Store, r *ring.Ring) (moved int, err error) {
	for last := ""; ; {
		rows, err := from.db.Query(ctx, "SELECT code, target, shop FROM links WHERE code > $1 ORDER BY code LIMIT 1000", last)
		if err != nil {
			return moved, err
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
		if err != nil || len(found) == 0 {
			return moved, err
		}
		last = found[len(found)-1].Code

		away := map[string][]row{}
		for _, link := range found {
			if to := r.Of(link.Code); to != name {
				away[to] = append(away[to], link)
			}
		}
		for to, links := range away {
			if err := bring(ctx, from, s.stores[to], links); err != nil {
				return moved, err
			}
			moved += len(links)
		}
	}
}

type row struct {
	Code, Target string
	Shop         int
}

// bring first puts the links in the new place, and only then takes them out of the old one.
// If it stops halfway they are in both places, and that does no harm.
func bring(ctx context.Context, from, to *Store, links []row) error {
	codes, targets, shops := make([]string, len(links)), make([]string, len(links)), make([]int, len(links))
	for i, link := range links {
		codes[i], targets[i], shops[i] = link.Code, link.Target, link.Shop
	}
	if _, err := to.db.Exec(ctx, "INSERT INTO links (code, target, shop) SELECT * FROM unnest($1::text[], $2::text[], $3::int[]) ON CONFLICT DO NOTHING", codes, targets, shops); err != nil {
		return err
	}
	_, err := from.db.Exec(ctx, "DELETE FROM links WHERE code = ANY($1)", codes)
	return err
}

// Count says how many links there are in every database.
func (s *Shards) Count(ctx context.Context) (map[string]int, error) {
	count := map[string]int{}
	for name, store := range s.stores {
		var n int
		if err := store.db.QueryRow(ctx, "SELECT count(*) FROM links").Scan(&n); err != nil {
			return nil, err
		}
		count[name] = n
	}
	return count, nil
}
