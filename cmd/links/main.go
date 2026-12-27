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
)

func main() {
	store, err := links.Open(context.Background(), env("DATABASE_URL", "postgres://shop:shop@localhost:5440/links"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	front := &links.Front{Handler: links.Handler(links.Remember(store, links.NewCache(10_000, time.Minute)))}
	server := &http.Server{
		Addr:              env("ADDR", "localhost:8080"),
		Handler:           front,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Ctrl+C, or a new version that has to be started: say so, let nobody in any more, and finish what is under way.
	asked, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
