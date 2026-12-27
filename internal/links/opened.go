package links

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"
)

// Opened counts how often links are opened. It counts in memory, and writes that down every so often.
// If the computer falls over, the last bit of counting is lost.
type Opened struct {
	mu    sync.Mutex
	times map[string]int64
}

// Counting counts every link that is found. It stands in front of the cache, otherwise it misses most of the visitors.
func Counting(store Links, opened *Opened) Links {
	return counting{store, opened}
}

type counting struct {
	Links
	opened *Opened
}

func (c counting) Find(ctx context.Context, code string) (string, error) {
	target, err := c.Links.Find(ctx, code)
	if err == nil {
		c.opened.Count(code)
	}
	return target, err
}

// Count adds one visit.
func (o *Opened) Count(code string) { o.add(map[string]int64{code: 1}) }

// WriteDown brings what was counted to the store, until the context ends.
func (o *Opened) WriteDown(ctx context.Context, store *Store, every time.Duration) {
	for tick := time.Tick(every); ; {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			o.Last(store)
		}
	}
}

// Last writes down what is still in memory. If that does not work, it stays there for the next time.
func (o *Opened) Last(store *Store) {
	o.mu.Lock()
	times := o.times
	o.times = nil
	o.mu.Unlock()
	if len(times) == 0 {
		return
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := store.AddOpened(ctx, times); err != nil {
		slog.Error("visits not written down", "error", err)
		o.add(times)
	}
}

func (o *Opened) add(times map[string]int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.times == nil {
		o.times = make(map[string]int64, len(times))
	}
	for code, n := range times {
		o.times[code] += n
	}
}

// AddOpened adds a pile of visits in one go.
func (s *Store) AddOpened(ctx context.Context, times map[string]int64) error {
	// In a fixed order. Otherwise two servers can each hold a row that the other one is waiting for.
	codes := slices.Sorted(maps.Keys(times))
	counts := make([]int64, len(codes))
	for i, code := range codes {
		counts[i] = times[code]
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO opened (code, times) SELECT * FROM unnest($1::text[], $2::bigint[])
		ON CONFLICT (code) DO UPDATE SET times = opened.times + excluded.times`, codes, counts)
	if err != nil {
		return fmt.Errorf("add visits: %w", err)
	}
	return nil
}

// TimesOpened says how often a link was opened, as far as that has been written down.
func (s *Store) TimesOpened(ctx context.Context, code string) (times int64, err error) {
	err = s.db.QueryRow(ctx, "SELECT coalesce((SELECT times FROM opened WHERE code = $1), 0)", code).Scan(&times)
	return times, err
}
