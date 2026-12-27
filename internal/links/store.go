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
CREATE TABLE IF NOT EXISTS links (
  id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  target  text        NOT NULL,
  shop    integer     NOT NULL,
  made_at timestamptz NOT NULL DEFAULT now()
)`

// Store keeps the links in PostgreSQL.
type Store struct {
	db *pgxpool.Pool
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
	return &Store{db}, nil
}

func (s *Store) Close() { s.db.Close() }

// Add keeps a link and gives back its code.
func (s *Store) Add(ctx context.Context, target string, shop int) (string, error) {
	var id int64
	err := s.db.QueryRow(ctx, "INSERT INTO links (target, shop) VALUES ($1, $2) RETURNING id", target, shop).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("add link: %w", err)
	}
	return FromNumber(id), nil
}

// Find says where a code goes.
func (s *Store) Find(ctx context.Context, code string) (string, error) {
	id, ok := ToNumber(code)
	if !ok {
		return "", ErrUnknown
	}
	var target string
	err := s.db.QueryRow(ctx, "SELECT target FROM links WHERE id = $1", id).Scan(&target)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUnknown
	}
	if err != nil {
		return "", fmt.Errorf("find link: %w", err)
	}
	return target, nil
}
