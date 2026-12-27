// Command door stands in front of a number of servers.
//
//	go run ./cmd/door http://localhost:8081 http://localhost:8082
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/raqolbi/short-links/internal/door"
)

func main() {
	d, err := door.New(os.Args[1:]...)
	if err != nil || len(os.Args) < 2 {
		log.Fatal("give the addresses of the servers, such as http://localhost:8081")
	}
	d.TryAgain = true
	go d.Watch(context.Background(), time.Second)
	log.Println("the door is open on localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", d))
}
