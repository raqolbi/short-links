// Part 4: what does a cache do for us? On an ordinary day, on the day of a promotion, and at the first second of it.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/show"
)

// counting counts the questions that reach the database.
type counting struct {
	links.Links
	asked atomic.Int64
}

func (c *counting) Find(ctx context.Context, code string) (string, error) {
	c.asked.Add(1)
	return c.Links.Find(ctx, code)
}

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
	codes, err := store.Fill(ctx, 300_000)
	if err != nil {
		log.Fatal(err)
	}

	// A receipt is opened one to three times, soon after it was made. A promotion is opened by everybody.
	receipts := make([]string, 0, 600_000)
	for _, code := range codes[10:] {
		for range 1 + rand.IntN(3) {
			receipts = append(receipts, code)
		}
	}
	for i := range receipts { // the times that one receipt is opened are not directly behind each other
		j := min(i+rand.IntN(2000), len(receipts)-1)
		receipts[i], receipts[j] = receipts[j], receipts[i]
	}

	fmt.Println("100 visitors at the same time")
	var rows [][]any
	for _, day := range []struct {
		name  string
		promo float64 // the part of the visitors that opens one of ten promotions
	}{{"receipts only", 0}, {"a promotion, half of the visitors", 0.5}, {"a promotion, nine out of ten", 0.9}} {
		for _, room := range []int{0, 10_000} {
			counter := &counting{Links: store}
			var all links.Links = counter
			name := "no cache"
			if room > 0 {
				all = links.Remember(counter, links.NewCache(room, time.Minute))
				name = "10,000 links"
			}
			service := httptest.NewServer(links.Handler(all))
			client := load.Client()
			var place atomic.Int64
			ask := func(ctx context.Context) error {
				code := codes[rand.IntN(10)]
				if rand.Float64() >= day.promo {
					code = receipts[int(place.Add(1))%len(receipts)]
				}
				return load.Get(ctx, client, service.URL+"/"+code)
			}
			r := load.Workers(ctx, 100, 4*time.Second, ask)
			service.Close()
			asked := counter.asked.Load()
			rows = append(rows, []any{day.name, name, int(r.PerSecond()), int(float64(asked) / r.Took.Seconds()), fmt.Sprintf("%3.0f%%", 100*(1-float64(asked)/float64(len(r.Times)))), r.At(50), r.At(99)})
		}
	}
	show.Table([]string{"who comes", "cache", "per second", "to the database", "saved", "half within", "99% within"}, rows)

	fmt.Println("\nThe first second: 2,000 visitors open the same new link at once")
	rows = nil
	for _, kind := range []string{"no cache", "a cache that everybody fills", "a cache, and one who asks"} {
		counter := &counting{Links: store}
		var find func(context.Context, string) (string, error)
		cache := links.NewCache(10_000, time.Minute)
		switch kind {
		case "no cache":
			find = counter.Find
		case "a cache, and one who asks":
			find = links.Remember(counter, cache).Find
		default:
			find = func(ctx context.Context, code string) (string, error) {
				if target, ok := cache.Get(code); ok {
					return target, nil
				}
				target, err := counter.Find(ctx, code)
				if err == nil {
					cache.Put(code, target)
				}
				return target, err
			}
		}
		var visitors sync.WaitGroup
		start := make(chan struct{})
		for range 2000 {
			visitors.Go(func() {
				<-start
				if _, err := find(ctx, codes[0]); err != nil {
					log.Fatal(err)
				}
			})
		}
		begin := time.Now()
		close(start)
		visitors.Wait()
		rows = append(rows, []any{kind, int(counter.asked.Load()), time.Since(begin)})
	}
	show.Table([]string{"how", "questions to the database", "all of them helped after"}, rows)
}
