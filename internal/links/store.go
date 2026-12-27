// Package links makes short links and remembers where they go.
package links

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUnknown says that this link does not exist.
var ErrUnknown = errors.New("unknown link")

const schema = `
SELECT pg_advisory_xact_lock(5440); -- two servers may start at the same moment
CREATE TABLE IF NOT EXISTS links (
  code    text COLLATE "C" PRIMARY KEY,
  target  text        NOT NULL,
  shop    integer     NOT NULL,
  made_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS opened (
  code  text COLLATE "C" PRIMARY KEY,
  times bigint NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs (
  id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  code  text COLLATE "C" NOT NULL,
  after timestamptz NOT NULL DEFAULT now(),
  tries integer     NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS jobs_after ON jobs (after)`

// Store keeps the links in PostgreSQL.
type Store struct {
	db   *pgxpool.Pool
	draw func() string // makes a new code
}

// Open connects to the database and makes the table if it is not there yet.
func Open(ctx context.Context, url string) (*Store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("make table: %w", err)
	}
	return &Store{db, func() string { return Random(CodeLength) }}, nil
}

func (s *Store) Close() { s.db.Close() }

// Add keeps a link under a code that nobody else has, and gives back that code.
// The job to check the target is written down in the same breath: there is never a link without a job.
func (s *Store) Add(ctx context.Context, target string, shop int) (string, error) {
	for range 5 {
		code := s.draw()
		if done, err := s.put(ctx, code, target, shop); err != nil {
			return "", err
		} else if done {
			return code, nil
		}
		// Somebody already has this one. Draw another.
	}
	return "", errors.New("add link: no free code after five tries")
}

// put keeps a link under this code, or says false if somebody already has it.
func (s *Store) put(ctx context.Context, code, target string, shop int) (bool, error) {
	done, err := s.db.Exec(ctx, `
		WITH link AS (
		  INSERT INTO links (code, target, shop) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING RETURNING code
		)
		INSERT INTO jobs (code) SELECT code FROM link`, code, target, shop)
	if err != nil {
		return false, fmt.Errorf("add link: %w", err)
	}
	return done.RowsAffected() == 1, nil
}

// Find says where a code goes.
func (s *Store) Find(ctx context.Context, code string) (string, error) {
	if len(code) != CodeLength {
		return "", ErrUnknown
	}
	var target string
	err := s.db.QueryRow(ctx, "SELECT target FROM links WHERE code = $1", code).Scan(&target)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUnknown
	}
	if err != nil {
		return "", fmt.Errorf("find link: %w", err)
	}
	return target, nil
}
