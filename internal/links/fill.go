package links

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Fill throws everything away, puts in a number of links at once, and gives back their codes. For measuring only.
func (s *Store) Fill(ctx context.Context, count int) ([]string, error) {
	if _, err := s.db.Exec(ctx, "TRUNCATE links, opened, jobs RESTART IDENTITY"); err != nil {
		return nil, fmt.Errorf("empty the table: %w", err)
	}
	codes := make([]string, count)
	now := time.Now()
	_, err := s.db.CopyFrom(ctx, pgx.Identifier{"links"}, []string{"code", "target", "shop", "made_at"},
		pgx.CopyFromSlice(count, func(i int) ([]any, error) {
			codes[i] = Random(CodeLength)
			return []any{codes[i], "https://receipts.example/" + codes[i], i % 2000, now}, nil
		}))
	if err != nil {
		return nil, fmt.Errorf("fill the table: %w", err)
	}
	if _, err := s.db.Exec(ctx, "VACUUM ANALYZE links"); err != nil {
		return nil, fmt.Errorf("vacuum: %w", err)
	}
	return codes, nil
}
