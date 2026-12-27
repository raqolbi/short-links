// Part 7: the other side does not answer. Who suffers from that, and what do our repeated questions do to it?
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
	"github.com/raqolbi/short-links/internal/other"
	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	ctx := context.Background()
	hanging(ctx)
	fmt.Println()
	repeating(ctx)
}

// hanging: ten connections to the database, 200 visitors a second who open links, and ten a second who make one.
// Making a link asks the other side whether the address is safe, and the other side hangs.
func hanging(ctx context.Context) {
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

	fmt.Println("200 visitors a second open a link. Meanwhile ten a second make one, and for that we ask the other side")
	var rows [][]any
	for _, test := range []struct {
		name    string
		hangs   bool
		inside  bool // ask while holding a connection to the database
		timeout time.Duration
	}{
		{"the other side answers in 20 ms", false, true, time.Hour},
		{"it hangs, and we wait", true, true, time.Hour},
		{"it hangs, and we wait 1 second at most", true, true, time.Second},
		{"the same, without holding a connection", true, false, time.Second},
	} {
		config, err := pgxpool.ParseConfig(url)
		if err != nil {
			log.Fatal(err)
		}
		config.MaxConns = 10
		db, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			log.Fatal(err)
		}
		round, stop := context.WithCancel(ctx)
		safe := func(ctx context.Context) error {
			ctx, stop := context.WithTimeout(ctx, test.timeout)
			defer stop()
			if test.hangs {
				<-ctx.Done()
				return ctx.Err()
			}
			time.Sleep(20 * time.Millisecond)
			return nil
		}
		go load.Visitors(round, 10, 5*time.Second, func(context.Context) error {
			if !test.inside {
				return safe(round)
			}
			tx, err := db.Begin(round)
			if err != nil {
				return err
			}
			defer tx.Rollback(ctx)
			return safe(round)
		})
		r := load.Visitors(ctx, 200, 5*time.Second, func(ctx context.Context) error {
			ctx, stop := context.WithTimeout(ctx, 3*time.Second) // nobody waits longer than this for a link
			defer stop()
			var target string
			return db.QueryRow(ctx, "SELECT target FROM links WHERE code = $1", codes[rand.IntN(len(codes))]).Scan(&target)
		})
		stop()
		db.Close()
		rows = append(rows, []any{test.name, len(r.Times) + r.Failed, r.Failed, r.At(50), r.At(99)})
	}
	show.Table([]string{"what happens", "visitors", "gave up", "half within", "99% within"}, rows)
}

// slowServer can do so much at a time. It does not notice that somebody has stopped waiting, just like most real ones.
type slowServer struct {
	queue chan chan struct{}
	stuck atomic.Bool
}

func newSlowServer(ctx context.Context, workers int, takes time.Duration) *slowServer {
	s := &slowServer{queue: make(chan chan struct{}, 100_000)}
	for range workers {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case done := <-s.queue:
					for s.stuck.Load() {
						time.Sleep(5 * time.Millisecond)
					}
					time.Sleep(takes)
					close(done)
				}
			}
		}()
	}
	return s
}

func (s *slowServer) ask(ctx context.Context) error {
	done := make(chan struct{})
	s.queue <- done
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// repeating: the other side can do 100 a second and gets 70. Then it stands still for two seconds.
func repeating(ctx context.Context) {
	fmt.Println("The other side can do 100 a second, and gets 70. In seconds 3 and 4 it stands still. Good answers per second:")
	const seconds = 12
	names := []string{"what we do if it fails"}
	for i := range seconds {
		names = append(names, fmt.Sprint(i+1))
	}
	names = append(names, "asked")
	var rows [][]any
	for _, way := range []string{"nothing", "ask again at once, three times", "wait longer each time", "wait, seven times a second at most", "wait, and a fuse"} {
		round, stop := context.WithCancel(ctx)
		server := newSlowServer(round, 5, 50*time.Millisecond)
		var asked atomic.Int64
		one := func(ctx context.Context) error {
			asked.Add(1)
			ctx, stop := context.WithTimeout(ctx, 300*time.Millisecond)
			defer stop()
			return server.ask(ctx)
		}
		fuse := &other.Fuse{Failures: 10, Rest: time.Second}
		again := &other.Bucket{PerSecond: 7, Room: 7} // one in ten may ask again
		var mu sync.Mutex
		good := make([]int, seconds)
		start := time.Now()
		time.AfterFunc(2*time.Second, func() { server.stuck.Store(true) })
		time.AfterFunc(4*time.Second, func() { server.stuck.Store(false) })
		load.Visitors(round, 70, seconds*time.Second, func(ctx context.Context) error {
			var err error
			switch way {
			case "nothing":
				err = one(ctx)
			case "ask again at once, three times":
				for range 4 {
					if err = one(ctx); err == nil {
						break
					}
				}
			case "wait longer each time":
				err = other.Patient(ctx, 4, 500*time.Millisecond, one)
			case "wait, seven times a second at most":
				first := true
				err = other.Patient(ctx, 4, 500*time.Millisecond, func(ctx context.Context) error {
					if !first && !again.Allow() {
						return other.ErrAway
					}
					first = false
					return one(ctx)
				})
			default:
				err = other.Patient(ctx, 4, 500*time.Millisecond, func(ctx context.Context) error { return fuse.Do(ctx, one) })
			}
			if second := int(time.Since(start) / time.Second); err == nil && second < seconds {
				mu.Lock()
				good[second]++
				mu.Unlock()
			}
			return err
		})
		stop()
		row := []any{way}
		for _, n := range good {
			row = append(row, n)
		}
		rows = append(rows, append(row, int(asked.Load())))
	}
	show.Table(names, rows)
}
