// Part 5: one server is pulled out of the wall for two seconds. How many visitors notice?
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"

	"github.com/raqolbi/short-links/internal/door"
	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/show"
)

const perSecond = 500

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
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
	client := load.Client()

	fmt.Printf("%d visitors a second for six seconds. Somewhere in the third second one server falls over, two seconds later it is back.\n", perSecond)
	var rows [][]any
	for _, test := range []struct {
		name    string
		servers int
		watch   time.Duration
		again   bool
	}{
		{"one server", 1, 0, false},
		{"two servers, in turn", 2, 0, false},
		{"and a look at them every second", 2, time.Second, false},
		{"and trying the other one", 2, time.Second, true},
	} {
		servers := make([]*machine, test.servers)
		addresses := make([]string, test.servers)
		for i := range servers {
			servers[i] = &machine{address: "localhost:0"}
			servers[i].start(store)
			addresses[i] = "http://" + servers[i].address
		}
		d, err := door.New(addresses...)
		if err != nil {
			log.Fatal(err)
		}
		d.TryAgain = test.again
		round, stop := context.WithCancel(ctx)
		if test.watch > 0 {
			go d.Watch(round, test.watch)
		}
		front := httptest.NewServer(d)

		var accident sync.WaitGroup
		accident.Go(func() {
			time.Sleep(2300 * time.Millisecond)
			servers[0].server.Close() // no goodbye: the connections are cut off
			time.Sleep(2 * time.Second)
			servers[0].start(store)
		})
		r := load.Visitors(ctx, perSecond, 6*time.Second, func(ctx context.Context) error {
			return load.Get(ctx, client, front.URL+"/"+codes[rand.IntN(len(codes))])
		})
		rows = append(rows, []any{test.name, len(r.Times) + r.Failed, r.Failed, r.At(50), r.At(99)})

		accident.Wait()
		stop()
		front.Close()
		for _, s := range servers {
			s.server.Close()
		}
	}
	show.Table([]string{"what is there", "visitors", "saw an error", "half within", "99% within"}, rows)

	fmt.Println("\nA new version: both servers are stopped and started, one after the other. Starting takes a second")
	rows = nil
	for _, test := range []struct {
		name   string
		polite bool
	}{{"just stop it", false}, {"let it finish first", true}} {
		a, b := &machine{address: "localhost:0"}, &machine{address: "localhost:0"}
		a.start(store)
		b.start(store)
		d, err := door.New("http://"+a.address, "http://"+b.address)
		if err != nil {
			log.Fatal(err)
		}
		round, stop := context.WithCancel(ctx)
		go d.Watch(round, time.Second)
		front := httptest.NewServer(d)
		var renewal sync.WaitGroup
		renewal.Go(func() {
			time.Sleep(500 * time.Millisecond) // halfway between two looks: that is how long the door does not know it, on average
			for _, m := range []*machine{a, b} {
				time.Sleep(time.Second)
				if test.polite {
					m.front.Leave()
					time.Sleep(2 * time.Second) // give the door the time to look
					m.server.Shutdown(ctx)
				} else {
					m.server.Close()
				}
				time.Sleep(time.Second)
				m.start(store)
				time.Sleep(time.Second)
			}
		})
		r := load.Visitors(ctx, perSecond, 11*time.Second, func(ctx context.Context) error {
			return load.Get(ctx, client, front.URL+"/"+codes[rand.IntN(len(codes))])
		})
		rows = append(rows, []any{test.name, len(r.Times) + r.Failed, r.Failed})
		renewal.Wait()
		stop()
		front.Close()
		a.server.Close()
		b.server.Close()
	}
	show.Table([]string{"how", "visitors", "saw an error"}, rows)
}

// machine is one server that we can stop and start again on the same address.
type machine struct {
	address string
	server  *http.Server
	front   *links.Front
}

func (m *machine) start(store links.Links) {
	var listener net.Listener
	for range 50 { // it may take a moment before the address is free again
		var err error
		if listener, err = net.Listen("tcp", m.address); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if listener == nil {
		log.Fatal("cannot listen on ", m.address)
	}
	m.address = listener.Addr().String()
	m.front = &links.Front{Handler: links.Handler(links.Remember(store, links.NewCache(10_000, time.Minute)))}
	server := &http.Server{Handler: m.front}
	m.server = server
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Println(err)
		}
	}()
}
