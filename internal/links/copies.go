package links

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// OpenCopy connects to a copy of the database. You can read from it, but not write.
func OpenCopy(ctx context.Context, url string) (*Store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open copy: %w", err)
	}
	return &Store{db: db}, nil
}

// WithCopy finds links in a copy. If the copy does not know one, or does not answer, it asks the first database.
// Making a link always goes to the first one.
func WithCopy(first, copy Links) Links {
	return withCopy{first, copy}
}

type withCopy struct {
	Links
	copy Links
}

func (w withCopy) Find(ctx context.Context, code string) (string, error) {
	if target, err := w.copy.Find(ctx, code); err == nil {
		return target, nil
	}
	return w.Links.Find(ctx, code)
}
