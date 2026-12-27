// Command links is the service: it makes short links and sends visitors on.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/other"
)

func main() {
	store, err := links.Open(context.Background(), env("DATABASE_URL", "postgres://shop:shop@localhost:5440/links"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	var all links.Links = store
	if url := os.Getenv("COPY_URL"); url != "" {
		copy, err := links.OpenCopy(context.Background(), url)
		if err != nil {
			log.Fatal(err)
		}
		defer copy.Close()
		all = links.WithCopy(store, copy)
	}
	opened := new(links.Opened)
	all = links.Counting(links.Remember(all, links.NewCache(10_000, time.Minute)), opened)
	front := &links.Front{Handler: links.Handler(all)}
	server := &http.Server{
		Addr:              env("ADDR", "localhost:8080"),
		Handler:           front,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Ctrl+C, or a new version that has to be started: say so, let nobody in any more, and finish what is under way.
	asked, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	counted := make(chan struct{})
	go func() {
		defer close(counted)
		opened.WriteDown(asked, store, time.Second)
	}()
	go func() {
		if err := store.Work(asked, 30*time.Second, check); err != nil && asked.Err() == nil {
			log.Println("no more checks:", err)
		}
	}()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		<-asked.Done()
		stop() // whoever presses Ctrl+C a second time does not want to wait
		log.Println("leaving")
		front.Leave()
		time.Sleep(2 * time.Second) // the door looks every second
		patience, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		server.Shutdown(patience)
	}()

	log.Println("listening on", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-finished
	<-counted
	opened.Last(store) // what came in while we were stopping
}

// After five failures in a row we leave the other side alone for ten seconds.
var fuse = &other.Fuse{Failures: 5, Rest: 10 * time.Second}

func check(ctx context.Context, job links.Job) error {
	return fuse.Do(ctx, func(ctx context.Context) error {
		ctx, stop := context.WithTimeout(ctx, 2*time.Second)
		defer stop()
		return ask(ctx, job.Target)
	})
}

// ask asks somebody else whether an address is safe. There is no such service on your computer, so here everything is.
func ask(ctx context.Context, address string) error {
	return ctx.Err()
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
