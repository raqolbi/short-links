package links

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Job is something that has to be done for a link, some time later.
type Job struct {
	ID     int64
	Code   string
	Target string
	Tries  int // this one included
}

// Take gives you a job, and nobody else gets it for a while. If you have not finished it by then, it goes to another worker,
// and that one gets twice as long. So a job that never works comes back less and less often.
// It says false if there is nothing to do.
func (s *Store) Take(ctx context.Context, while time.Duration) (job Job, ok bool, err error) {
	err = s.db.QueryRow(ctx, `
		UPDATE jobs SET after = now() + $1::interval * least(2 ^ tries, 1000), tries = tries + 1
		WHERE id = (SELECT id FROM jobs WHERE after <= now() ORDER BY after LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id, code, (SELECT target FROM links WHERE links.code = jobs.code), tries`,
		while).Scan(&job.ID, &job.Code, &job.Target, &job.Tries)
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("take a job: %w", err)
	}
	return job, true, nil
}

// Done takes a job off the list.
func (s *Store) Done(ctx context.Context, job Job) error {
	if _, err := s.db.Exec(ctx, "DELETE FROM jobs WHERE id = $1", job.ID); err != nil {
		return fmt.Errorf("finish a job: %w", err)
	}
	return nil
}

// Work does the jobs one by one, until the context ends.
func (s *Store) Work(ctx context.Context, while time.Duration, do func(context.Context, Job) error) error {
	for ctx.Err() == nil {
		job, ok, err := s.Take(ctx, while)
		if err != nil {
			return err
		}
		if !ok {
			select {
			case <-ctx.Done():
			case <-time.After(100 * time.Millisecond):
			}
			continue
		}
		if err := do(ctx, job); err != nil {
			continue // it stays on the list, and comes back later
		}
		if err := s.Done(ctx, job); err != nil {
			return err
		}
	}
	return ctx.Err()
}
