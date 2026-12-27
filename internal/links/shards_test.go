package links

import (
	"context"
	"net/url"
	"testing"

	"github.com/raqolbi/short-links/internal/ring"
)

// database makes a new database next to the usual one, and gives its store.
func database(t *testing.T, name string) *Store {
	main := open(t)
	if _, err := main.db.Exec(t.Context(), "DROP DATABASE IF EXISTS "+name); err != nil {
		t.Fatal(err)
	}
	if _, err := main.db.Exec(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(main.db.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	u.Path = name
	store, err := Open(t.Context(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Close()
		main.db.Exec(context.Background(), "DROP DATABASE "+name)
	})
	return store
}

func TestADatabaseMore(t *testing.T) {
	stores := map[string]*Store{"a": database(t, "shard_test_a"), "b": database(t, "shard_test_b"), "c": database(t, "shard_test_c")}
	all := NewShards(stores, ring.New(100, "a", "b"))
	codes := map[string]string{}
	for _, target := range []string{"https://receipts.example/1", "https://receipts.example/2", "https://receipts.example/3"} {
		for range 100 {
			code, err := all.Add(t.Context(), target, 1)
			if err != nil {
				t.Fatal(err)
			}
			codes[code] = target
		}
	}
	check := func(when string) {
		for code, want := range codes {
			if target, err := all.Find(t.Context(), code); err != nil || target != want {
				t.Fatalf("%s: %s goes to %q, %v", when, code, target, err)
			}
		}
	}
	check("before")
	moved, err := all.Divide(t.Context(), ring.New(100, "a", "b", "c"))
	if err != nil {
		t.Fatal(err)
	}
	check("after")
	count, err := all.Count(t.Context())
	if err != nil || count["c"] != moved || count["a"]+count["b"]+count["c"] != len(codes) || moved < 50 || moved > 150 {
		t.Errorf("%d moved, %v, %v", moved, count, err)
	}
}
