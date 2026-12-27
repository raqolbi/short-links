// Part 1: how long does it take on this computer? The time of one step, from memory to a safe place on the disk.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://shop:shop@localhost:5440/links"
	}
	ctx := context.Background()
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Fatal("no database: ", err)
	}
	defer db.Close(ctx)
	must(db.Exec(ctx, "DROP TABLE IF EXISTS measure"))
	must(db.Exec(ctx, "CREATE TABLE measure (id bigint PRIMARY KEY, target text NOT NULL)"))
	must(db.Exec(ctx, "INSERT INTO measure SELECT n, 'https://receipts.example/' || md5(n::text) FROM generate_series(1, 1000000) n"))
	must(db.Exec(ctx, "VACUUM ANALYZE measure"))
	size := func(what string) (bytes int64) {
		if err := db.QueryRow(ctx, "SELECT "+what+"('measure')").Scan(&bytes); err != nil {
			log.Fatal(err)
		}
		return bytes
	}
	table, index := size("pg_table_size"), size("pg_indexes_size")

	memory := make(map[int]string, 1_000_000)
	for i := range 1_000_000 {
		memory[i] = fmt.Sprint("https://receipts.example/", i)
	}
	nothing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer nothing.Close()

	next := int64(1_000_000)
	var target string
	steps := []struct {
		name string
		do   func()
	}{
		{"look something up in memory", func() { target = memory[rand.IntN(1_000_000)] }},
		{"ask another program on this computer", func() {
			answer, err := http.Get(nothing.URL)
			if err != nil {
				log.Fatal(err)
			}
			answer.Body.Close()
		}},
		{"look up one row out of a million", func() {
			if err := db.QueryRow(ctx, "SELECT target FROM measure WHERE id = $1", rand.IntN(1_000_000)+1).Scan(&target); err != nil {
				log.Fatal(err)
			}
		}},
		{"add a row, and be sure that it stays", func() {
			next++
			must(db.Exec(ctx, "INSERT INTO measure VALUES ($1, $2)", next, target))
		}},
	}

	var rows [][]any
	var first time.Duration
	for _, step := range steps {
		one := middle(step.do)
		if first == 0 {
			first = one
		}
		rows = append(rows, []any{step.name, one, int(time.Second / one), int(one / first)})
	}
	show.Table([]string{"step", "takes", "in one second", "times the first"}, rows)

	fmt.Printf("\nA million links: %s MB, and %s MB for the index\n", show.Text(int(table/1_000_000)), show.Text(int(index/1_000_000)))
	must(db.Exec(ctx, "DROP TABLE measure"))
}

// middle does something many times and gives the time of the one in the middle.
func middle(do func()) time.Duration {
	const together = 100 // a single step in memory is too short for the clock
	start := time.Now()
	for range together {
		do()
	}
	if quick := time.Since(start) / together; quick < 10*time.Microsecond {
		var times []time.Duration
		for range 10_000 {
			start := time.Now()
			for range together {
				do()
			}
			times = append(times, time.Since(start)/together)
		}
		slices.Sort(times)
		return times[len(times)/2]
	}
	var times []time.Duration
	for range 2000 {
		start := time.Now()
		do()
		times = append(times, time.Since(start))
	}
	slices.Sort(times)
	return times[len(times)/2]
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}
