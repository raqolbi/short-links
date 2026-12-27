package links

import (
	"context"
	"fmt"
)

// Fill throws everything away, puts in a number of links at once, and gives back their codes. For measuring only.
func (s *Store) Fill(ctx context.Context, count int) ([]string, error) {
	if _, err := s.db.Exec(ctx, "TRUNCATE links RESTART IDENTITY"); err != nil {
		return nil, fmt.Errorf("empty the table: %w", err)
	}
	if _, err := s.db.Exec(ctx, "INSERT INTO links (target, shop) SELECT 'https://receipts.example/' || md5(n::text), n % 2000 FROM generate_series(1, $1) n", count); err != nil {
		return nil, fmt.Errorf("fill the table: %w", err)
	}
	if _, err := s.db.Exec(ctx, "VACUUM ANALYZE links"); err != nil {
		return nil, fmt.Errorf("vacuum: %w", err)
	}
	codes := make([]string, count)
	for i := range codes {
		codes[i] = FromNumber(int64(i + 1))
	}
	return codes, nil
}
