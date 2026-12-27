// Command load opens one link over and over again and says how long that takes.
//
//	go run ./cmd/load -url http://localhost:8080/1 -workers 50
//	go run ./cmd/load -url http://localhost:8080/1 -visitors 200
package main

import (
	"context"
	"flag"
	"time"

	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	url := flag.String("url", "http://localhost:8080/1", "the link to open")
	workers := flag.Int("workers", 10, "how many ask at the same time, each waiting for its answer")
	visitors := flag.Float64("visitors", 0, "or: how many come in per second, without waiting for each other")
	round := flag.Duration("for", 5*time.Second, "how long")
	flag.Parse()

	client := load.Client()
	ask := func(ctx context.Context) error { return load.Get(ctx, client, *url) }
	var r load.Result
	if *visitors > 0 {
		r = load.Visitors(context.Background(), *visitors, *round, ask)
	} else {
		r = load.Workers(context.Background(), *workers, *round, ask)
	}
	show.Table([]string{"good", "failed", "per second", "half within", "99% within", "slowest"},
		[][]any{{len(r.Times), r.Failed, r.PerSecond(), r.At(50), r.At(99), r.At(100)}})
}
