// Part 9: dividing the links over several databases, and what happens if there comes one more.
//
//	go run ./parts/09                 divide and move
//	go run ./parts/09 -big 30000000   first look if one database is really too small
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/url"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/raqolbi/short-links/internal/links"
	"github.com/raqolbi/short-links/internal/load"
	"github.com/raqolbi/short-links/internal/ring"
	"github.com/raqolbi/short-links/internal/show"
)

func main() {
	rows := flag.Int("big", 0, "how many rows the largest table gets")
	flag.Parse()
	ctx := context.Background()
	address := os.Getenv("DATABASE_URL")
	if address == "" {
		address = "postgres://shop:shop@localhost:5440/links"
	}
	db, err := pgx.Connect(ctx, address)
	if err != nil {
		log.Fatal("no database: ", err)
	}
	defer db.Close(ctx)
	if *rows > 0 {
		big(ctx, db, *rows)
		return
	}

	places := []string{"links_a", "links_b", "links_c", "links_d", "links_e"}
	fmt.Println("A million codes over four databases. Then there comes a fifth")
	codes := make([]string, 1_000_000)
	for i := range codes {
		codes[i] = links.Random(links.CodeLength)
	}
	var table [][]any
	remainder := func(count int) func(string) string {
		return func(code string) string { return places[ring.Number(code)%uint64(count)] }
	}
	for _, way := range []struct {
		name          string
		before, after func(string) string
	}{
		{"remainder of a division", remainder(4), remainder(5)},
		{"ring, every database 1 point", ring.New(1, places[:4]...).Of, ring.New(1, places...).Of},
		{"ring, every database 10 points", ring.New(10, places[:4]...).Of, ring.New(10, places...).Of},
		{"ring, every database 200 points", ring.New(200, places[:4]...).Of, ring.New(200, places...).Of},
	} {
		moved := 0
		count := map[string]int{}
		for _, code := range codes {
			to := way.after(code)
			count[to]++
			if way.before(code) != to {
				moved++
			}
		}
		least, most := len(codes), 0
		for _, place := range places {
			least, most = min(least, count[place]), max(most, count[place])
		}
		table = append(table, []any{way.name, percent(moved, len(codes)), percent(least, len(codes)), percent(most, len(codes))})
	}
	show.Table([]string{"how", "has to move", "smallest gets", "largest gets"}, table)

	divide(ctx, db, address, places)
}

// divide does it for real: four databases, 100,000 links, and a fifth database while visitors keep coming.
func divide(ctx context.Context, db *pgx.Conn, address string, places []string) {
	stores := map[string]*links.Store{}
	for _, place := range places {
		must(db.Exec(ctx, "DROP DATABASE IF EXISTS "+place))
		must(db.Exec(ctx, "CREATE DATABASE "+place))
		u, err := url.Parse(address)
		if err != nil {
			log.Fatal(err)
		}
		u.Path = place
		if stores[place], err = links.Open(ctx, u.String()); err != nil {
			log.Fatal(err)
		}
	}
	all := links.NewShards(stores, ring.New(200, places[:4]...))

	codes := make([]string, 100_000)
	var makers sync.WaitGroup
	for maker := range 20 {
		makers.Go(func() {
			for i := maker; i < len(codes); i += 20 {
				code, err := all.Add(ctx, fmt.Sprint("https://receipts.example/", i), 1)
				if err != nil {
					log.Fatal(err)
				}
				codes[i] = code
			}
		})
	}
	makers.Wait()

	count := func() (row []any) {
		in, err := all.Count(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, place := range places {
			row = append(row, in[place])
		}
		return row
	}
	table := [][]any{append([]any{"before"}, count()...)}
	visitors, stop := context.WithCancel(ctx)
	seen := make(chan load.Result)
	go func() {
		seen <- load.Visitors(visitors, 1000, time.Minute, func(context.Context) error {
			_, err := all.Find(ctx, codes[rand.IntN(len(codes))])
			return err
		})
	}()
	start := time.Now()
	moved, err := all.Divide(ctx, ring.New(200, places...))
	if err != nil {
		log.Fatal(err)
	}
	took := time.Since(start)
	stop()
	r := <-seen
	table = append(table, append([]any{"after"}, count()...))

	fmt.Println("\nFor real: 100,000 links, and visitors who keep coming while the fifth database is filled")
	show.Table(append([]string{""}, places...), table)
	fmt.Printf("%s links moved in %s. Meanwhile %s visitors, and %d of them were told that a link does not exist.\n", show.Text(moved), show.Text(took), show.Text(len(r.Times)+r.Failed), r.Failed)
	for _, place := range places {
		stores[place].Close()
		must(db.Exec(ctx, "DROP DATABASE "+place))
	}
}

func big(ctx context.Context, db *pgx.Conn, most int) {
	fmt.Println("One table that gets bigger and bigger")
	must(db.Exec(ctx, `DROP TABLE IF EXISTS big; CREATE TABLE big (LIKE links INCLUDING ALL)`))
	var table [][]any
	have := 0
	for _, rows := range []int{most / 100, most / 10, most} {
		start := time.Now()
		must(db.Exec(ctx, `INSERT INTO big (code, target, shop) SELECT substr(translate(encode(uuid_send(uuidv4()), 'base64'), '+/', 'Aa'), 1, 10), 'https://receipts.example/' || md5(n::text), n % 2000 FROM generate_series($1::int, $2) n ON CONFLICT DO NOTHING`, have+1, rows))
		filled := time.Since(start)
		have = rows
		must(db.Exec(ctx, "VACUUM ANALYZE big"))
		var size int64
		if err := db.QueryRow(ctx, "SELECT pg_total_relation_size('big')").Scan(&size); err != nil {
			log.Fatal(err)
		}
		sample, err := db.Query(ctx, "SELECT code FROM big TABLESAMPLE SYSTEM (0.1) LIMIT 20000")
		if err != nil {
			log.Fatal(err)
		}
		codes, err := pgx.CollectRows(sample, pgx.RowTo[string])
		if err != nil {
			log.Fatal(err)
		}
		rand.Shuffle(len(codes), func(i, j int) { codes[i], codes[j] = codes[j], codes[i] })
		var times []time.Duration
		var target string
		for i := range 20_000 {
			start := time.Now()
			if err := db.QueryRow(ctx, "SELECT target FROM big WHERE code = $1", codes[i%len(codes)]).Scan(&target); err != nil {
				log.Fatal(err)
			}
			times = append(times, time.Since(start))
		}
		slices.Sort(times)
		table = append(table, []any{rows, show.Text(float64(size)/1e9) + " GB", filled, times[len(times)/2], times[len(times)*99/100]})
	}
	show.Table([]string{"links", "on the disk", "filling took", "finding one, half", "99% within"}, table)
	must(db.Exec(ctx, "DROP TABLE big"))
}

func percent(part, whole int) string {
	return fmt.Sprintf("%5.1f%%", 100*float64(part)/float64(whole))
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}
