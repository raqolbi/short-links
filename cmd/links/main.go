// Command links is the service: it makes short links and sends visitors on.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/raqolbi/short-links/internal/links"
)

func main() {
	store, err := links.Open(context.Background(), env("DATABASE_URL", "postgres://shop:shop@localhost:5440/links"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	server := &http.Server{
		Addr:              env("ADDR", "localhost:8080"),
		Handler:           links.Handler(links.Remember(store, links.NewCache(10_000, time.Minute))),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("listening on", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}
