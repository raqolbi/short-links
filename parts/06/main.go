// Part 6: what has to happen now, and what can wait? Counting visits, and work for later.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://shop:shop@localhost:5440/links"
	}
	store, err := links.Open(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	codes, err := store.Fill(ctx, 10_000)
	if err != nil {
		log.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatal(err)
	}
	config.MaxConns = 50
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, "DROP TABLE IF EXISTS visits; CREATE TABLE visits (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, code text NOT NULL, at timestamptz NOT NULL DEFAULT now())"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Counting visits, 50 at the same time")
	const plusOne = "INSERT INTO opened VALUES ($1, 1) ON CONFLICT (code) DO UPDATE SET times = opened.times + 1"
	memory := new(links.Opened)
	counting, stop := context.WithCancel(ctx)
	go memory.WriteDown(counting, store, time.Second)
	var rows [][]any
	for _, way := range []struct {
		name  string
		count func(context.Context) error
	}{
		{"add 1 to the row, all the same link", func(ctx context.Context) error { _, err := db.Exec(ctx, plusOne, codes[0]); return err }},
		{"add 1 to the row, 10,000 links", func(ctx context.Context) error {
			_, err := db.Exec(ctx, plusOne, codes[rand.IntN(len(codes))])
			return err
		}},
		{"a new row for every visit", func(ctx context.Context) error {
			_, err := db.Exec(ctx, "INSERT INTO visits (code) VALUES ($1)", codes[0])
			return err
		}},
		{"in memory, written down every second", func(context.Context) error { memory.Count(codes[0]); return nil }},
	} {
		r := load.Workers(ctx, 50, 3*time.Second, way.count)
		rows = append(rows, []any{way.name, int(r.PerSecond()), r.At(50), r.At(99)})
	}
	stop()
	show.Table([]string{"how", "per second", "half within", "99% within"}, rows)

	fmt.Println("\n600 jobs that take 20 ms each")
	rows = nil
	for _, workers := range []int{1, 4, 16} {
		add(ctx, store, 600)
		start := time.Now()
		done := work(ctx, store, workers, 600, time.Minute, func(links.Job) error { time.Sleep(20 * time.Millisecond); return nil })
		rows = append(rows, []any{workers, done, time.Since(start), int(600 / time.Since(start).Seconds())})
	}
	show.Table([]string{"workers", "done", "ready after", "per second"}, rows)

	fmt.Println("\n1,000 jobs, and one time in twenty a worker falls over halfway")
	rows = nil
	for _, order := range []string{"do it, then cross it off", "cross it off, then do it"} {
		add(ctx, store, 1000)
		var mu sync.Mutex
		times := map[string]int{}
		do := func(job links.Job) {
			mu.Lock()
			defer mu.Unlock()
			times[job.Code]++
		}
		falls := func() bool { return rand.IntN(20) == 0 }
		var idle atomic.Int64
		var all sync.WaitGroup
		for range 8 {
			all.Go(func() {
				for idle.Load() < 40 {
					job, ok, err := store.Take(ctx, 200*time.Millisecond)
					if err != nil {
						log.Fatal(err)
					}
					if !ok {
						idle.Add(1)
						time.Sleep(20 * time.Millisecond)
						continue
					}
					idle.Store(0)
					if order == "do it, then cross it off" {
						do(job)
						if falls() {
							continue
						}
						store.Done(ctx, job)
					} else {
						store.Done(ctx, job)
						if falls() {
							continue
						}
						do(job)
					}
				}
			})
		}
		all.Wait()
		twice := 0
		for _, n := range times {
			if n > 1 {
				twice++
			}
		}
		rows = append(rows, []any{order, 1000 - len(times), twice})
	}
	show.Table([]string{"in which order", "never done", "done more than once"}, rows)
	if _, err := db.Exec(ctx, "DROP TABLE visits"); err != nil {
		log.Fatal(err)
	}
}

func add(ctx context.Context, store *links.Store, count int) {
	if _, err := store.Fill(ctx, 1); err != nil {
		log.Fatal(err)
	}
	for i := range count {
		if _, err := store.Add(ctx, fmt.Sprint("https://receipts.example/", i), 1); err != nil {
			log.Fatal(err)
		}
	}
}

// work lets a number of workers do the jobs until so many are done.
func work(ctx context.Context, store *links.Store, workers, count int, while time.Duration, do func(links.Job) error) int {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var done atomic.Int64
	var all sync.WaitGroup
	for range workers {
		all.Go(func() {
			store.Work(ctx, while, func(_ context.Context, job links.Job) error {
				err := do(job)
				if err == nil && done.Add(1) == int64(count) {
					defer stop()
				}
				return err
			})
		})
	}
	all.Wait()
	return int(done.Load())
}
