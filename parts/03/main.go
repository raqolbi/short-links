// Part 3: how long should a code be, and what does the order of the keys do to the database?
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/show"
)

const year = 131_400_000 // links: 360,000 a day

func main() {
	fmt.Println("After one year, with 131 million links")
	var rows [][]any
	for _, length := range []int{5, 6, 7, 8, 10} {
		codes := math.Pow(62, float64(length))
		doubles := year * float64(year) / 2 / codes
		tries := codes / year
		rows = append(rows, []any{length, big(codes), few(doubles), big(tries), wait(tries / 1000)})
	}
	show.Table([]string{"letters", "different codes", "doubles", "tries to hit one", "at 1,000 a second"}, rows)

	fmt.Println("\nDrawing codes until one comes twice, average of 200 times")
	rows = nil
	for _, length := range []int{3, 4, 5} {
		total := 0
		for range 200 {
			seen := map[string]bool{}
			for code := links.Random(length); !seen[code]; code = links.Random(length) {
				seen[code] = true
			}
			total += len(seen) + 1
		}
		codes := math.Pow(62, float64(length))
		rows = append(rows, []any{length, big(codes), total / 200, int(math.Sqrt(math.Pi / 2 * codes))})
	}
	show.Table([]string{"letters", "different codes", "first double after", "according to the sum"}, rows)

	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://shop:shop@localhost:5440/links"
	}
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Fatal("no database: ", err)
	}
	defer db.Close(ctx)
	fmt.Println("\nFive million rows, half a million at a time")
	rows = nil
	for _, kind := range []struct{ name, column, value string }{
		{"a number that counts up", "bigint", "nextval('keys_counter')"},
		{"uuidv7, begins with the time", "uuid", "uuidv7()"},
		{"uuidv4, all random", "uuid", "uuidv4()"},
		{"ten random letters", `text COLLATE "C"`, "substr(translate(encode(uuid_send(uuidv4()), 'base64'), '+/', 'Aa'), 1, 10)"},
	} {
		must(db.Exec(ctx, "DROP TABLE IF EXISTS keys; DROP SEQUENCE IF EXISTS keys_counter; CREATE SEQUENCE keys_counter CACHE 1000; CREATE TABLE keys (key "+kind.column+" PRIMARY KEY, target text NOT NULL); CHECKPOINT"))
		var before string
		scan(db, "SELECT pg_current_wal_insert_lsn()", &before)
		var first, last time.Duration
		for i := range 10 {
			start := time.Now()
			must(db.Exec(ctx, "INSERT INTO keys SELECT "+kind.value+", 'https://receipts.example/' || md5(n::text) FROM generate_series(1, 500000) n ON CONFLICT DO NOTHING"))
			last = time.Since(start)
			if i == 0 {
				first = last
			}
		}
		var index, written int64
		scan(db, "SELECT pg_indexes_size('keys')", &index)
		scan(db, "SELECT pg_wal_lsn_diff(pg_current_wal_insert_lsn(), '"+before+"')::bigint", &written)
		rows = append(rows, []any{kind.name, first, last, int(index / 1e6), int(written / 1e6)})
	}
	show.Table([]string{"key", "first half million", "last half million", "index, MB", "written to the log, MB"}, rows)
	must(db.Exec(ctx, "DROP TABLE keys; DROP SEQUENCE keys_counter"))
}

func scan(db *pgx.Conn, question string, into any) {
	if err := db.QueryRow(context.Background(), question).Scan(into); err != nil {
		log.Fatal(err)
	}
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func big(n float64) string {
	for _, unit := range []struct {
		size float64
		name string
	}{{1e15, " quadrillion"}, {1e12, " trillion"}, {1e9, " billion"}, {1e6, " million"}} {
		if n >= unit.size {
			return show.Text(n/unit.size) + unit.name
		}
	}
	return show.Text(int(n))
}

func few(n float64) string {
	if n < 1 {
		return "less than 1"
	}
	return show.Text(int(n))
}

func wait(seconds float64) string {
	switch {
	case seconds < 1:
		return "at once"
	case seconds < 120:
		return fmt.Sprintf("%.0f seconds", seconds)
	case seconds < 7200:
		return fmt.Sprintf("%.0f minutes", seconds/60)
	case seconds < 86400*365:
		return fmt.Sprintf("%.0f days", seconds/86400)
	default:
		return fmt.Sprintf("%.0f years", seconds/86400/365)
	}
}
