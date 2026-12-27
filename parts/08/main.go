// Part 8: how far behind is the copy, who notices, and what is lost if the first database is gone?
//
//	go run ./parts/08           how far behind
//	go run ./parts/08 -lose     keep making links until the first database is gone, then go on with the copy
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	losing := flag.Bool("lose", false, "make links until the first database is gone")
	flag.Parse()
	ctx := context.Background()
	firstURL, copyURL := env("DATABASE_URL", "postgres://shop:shop@localhost:5440/links"), env("COPY_URL", "postgres://shop:shop@localhost:5441/links")
	first, err := links.Open(ctx, firstURL)
	if err != nil {
		log.Fatal(err)
	}
	defer first.Close()
	copy, err := links.OpenCopy(ctx, copyURL)
	if err != nil {
		log.Fatal(err)
	}
	defer copy.Close()
	if *losing {
		lose(ctx, first, copy, copyURL)
		return
	}
	if _, err := first.Fill(ctx, 100_000); err != nil {
		log.Fatal(err)
	}
	db, err := pgxpool.New(ctx, firstURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	behind, err := pgxpool.New(ctx, copyURL)
	if err != nil {
		log.Fatal(err)
	}
	defer behind.Close()

	var delays, visits [][]any
	for _, busy := range []string{"it is quiet", "50 at the same time make links", "somebody changes 100,000 rows at once"} {
		round, stop := context.WithCancel(ctx)
		var noise sync.WaitGroup
		switch busy {
		case "50 at the same time make links":
			noise.Go(func() {
				load.Workers(round, 50, time.Minute, func(ctx context.Context) error {
					_, err := first.Add(ctx, "https://receipts.example/busy", 1)
					return err
				})
			})
		case "somebody changes 100,000 rows at once":
			noise.Go(func() {
				for round.Err() == nil {
					db.Exec(round, "UPDATE links SET shop = shop + 1 WHERE code IN (SELECT code FROM links LIMIT 100000)")
				}
			})
		}
		time.Sleep(500 * time.Millisecond)

		// How long until a new link can be seen in the copy?
		var times []time.Duration
		for range 300 {
			code, err := first.Add(ctx, "https://receipts.example/new", 1)
			if err != nil {
				log.Fatal(err)
			}
			start := time.Now()
			for {
				if _, err := copy.Find(ctx, code); err == nil {
					break
				} else if !errors.Is(err, links.ErrUnknown) {
					log.Fatal(err)
				}
			}
			times = append(times, time.Since(start))
			time.Sleep(2 * time.Millisecond)
		}
		slices.Sort(times)
		delays = append(delays, []any{busy, times[150], times[297], times[299]})

		// And who opens a link directly after it was made?
		unknown := func(find func(context.Context, string) error) int {
			n := 0
			for range 300 {
				code, err := first.Add(ctx, "https://receipts.example/new", 1)
				if err != nil {
					log.Fatal(err)
				}
				if err := find(ctx, code); err != nil {
					n++
				}
			}
			return n
		}
		both := links.WithCopy(first, copy)
		var place string
		visits = append(visits, []any{busy,
			unknown(func(ctx context.Context, code string) error { _, err := copy.Find(ctx, code); return err }),
			unknown(func(ctx context.Context, code string) error { _, err := both.Find(ctx, code); return err }),
			unknown(func(ctx context.Context, code string) error {
				if err := db.QueryRow(ctx, "SELECT pg_current_wal_insert_lsn()").Scan(&place); err != nil {
					return err
				}
				if _, err := behind.Exec(ctx, "WAIT FOR LSN '"+place+"' WITH (TIMEOUT '5s')"); err != nil {
					return err
				}
				_, err := copy.Find(ctx, code)
				return err
			}),
		})
		stop()
		noise.Wait()
	}
	fmt.Println("How long until a new link can be seen in the copy?")
	show.Table([]string{"meanwhile", "half within", "99% within", "longest"}, delays)
	fmt.Println("\n300 times: make a link and open it at once. How many are told that it does not exist?")
	show.Table([]string{"meanwhile", "ask the copy", "then the first one", "let the copy wait"}, visits)
}

// lose makes links as fast as it can, until the first database is gone. Then the copy takes over, and we count.
func lose(ctx context.Context, first, copy *links.Store, copyURL string) {
	if _, err := first.Fill(ctx, 1000); err != nil {
		log.Fatal(err)
	}
	fmt.Println("making links. Now stop the first database, for example with: docker compose kill db")
	var mu sync.Mutex
	var promised []string
	var gone atomic.Bool
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() {
			for !gone.Load() {
				ctx, stop := context.WithTimeout(ctx, 2*time.Second)
				code, err := first.Add(ctx, "https://receipts.example/promised", 1)
				stop()
				if err != nil {
					gone.Store(true)
					return
				}
				mu.Lock()
				promised = append(promised, code)
				mu.Unlock()
			}
		})
	}
	all.Wait()

	start := time.Now()
	db, err := pgxpool.New(ctx, copyURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, "SELECT pg_promote()"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("the first one is gone. The copy took over in %s\n", show.Text(time.Since(start)))
	missing := 0
	for _, code := range promised {
		if _, err := copy.Find(ctx, code); err != nil {
			missing++
		}
	}
	fmt.Printf("links that we said were safe: %s. Not in the copy: %d\n", show.Text(len(promised)), missing)
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
