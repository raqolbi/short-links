// Part 2: how much can the simplest thing take? Everything on one computer, also the visitors.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"time"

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
	codes, err := store.Fill(ctx, 100_000)
	if err != nil {
		log.Fatal(err)
	}
	service := httptest.NewServer(links.Handler(store))
	defer service.Close()
	client := load.Client()

	open := func(ctx context.Context) error {
		return load.Get(ctx, client, service.URL+"/"+codes[rand.IntN(len(codes))])
	}
	add := func(ctx context.Context) error {
		return load.Post(ctx, client, service.URL+"/links", `{"target": "https://receipts.example/7f3a91c04e", "shop": 12}`)
	}
	load.Workers(ctx, 50, time.Second, open) // warm up

	names := []string{"at the same time", "per second", "half within", "99% within", "failed"}
	for _, test := range []struct {
		what string
		ask  func(context.Context) error
	}{{"Opening links", open}, {"Making links", add}} {
		fmt.Println(test.what)
		var rows [][]any
		for _, workers := range []int{1, 10, 100, 1000} {
			r := load.Workers(ctx, workers, 4*time.Second, test.ask)
			rows = append(rows, []any{workers, int(r.PerSecond()), r.At(50), r.At(99), r.Failed})
		}
		show.Table(names, rows)
		fmt.Println()
	}

	fmt.Println("Visitors who do not wait for each other")
	var rows [][]any
	for _, perSecond := range []float64{100, 1000, 4000, 8000, 10_000, 12_000, 14_000} {
		r := load.Visitors(ctx, perSecond, 4*time.Second, open)
		rows = append(rows, []any{int(perSecond), r.At(50), r.At(99), r.At(100), r.Failed})
	}
	show.Table([]string{"visitors per second", "half within", "99% within", "slowest", "failed"}, rows)
}
