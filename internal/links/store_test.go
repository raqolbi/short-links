package links

import (
	"errors"
	"os"
	"testing"
)

// open gives a store with an empty table, or skips the test if there is no database.
func open(t *testing.T) *Store {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	store, err := Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	if _, err := store.Fill(t.Context(), 10); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestAddAndFind(t *testing.T) {
	store := open(t)
	code, err := store.Add(t.Context(), "https://receipts.example/1", 7)
	if err != nil {
		t.Fatal(err)
	}
	if target, err := store.Find(t.Context(), code); err != nil || target != "https://receipts.example/1" {
		t.Errorf("%q goes to %q, %v", code, target, err)
	}
	for _, unknown := range []string{"", "short", "0123456789", "favicon.ico"} {
		if _, err := store.Find(t.Context(), unknown); !errors.Is(err, ErrUnknown) {
			t.Errorf("%q: %v", unknown, err)
		}
	}
}

func TestADoubleGetsAnotherCode(t *testing.T) {
	store := open(t)
	draws := []string{"AAAAAAAAAA", "AAAAAAAAAA", "AAAAAAAAAA", "BBBBBBBBBB"}
	store.draw = func() string {
		next := draws[0]
		draws = draws[1:]
		return next
	}
	first, err1 := store.Add(t.Context(), "https://receipts.example/first", 1)
	second, err2 := store.Add(t.Context(), "https://receipts.example/second", 2)
	if first != "AAAAAAAAAA" || second != "BBBBBBBBBB" || err1 != nil || err2 != nil {
		t.Errorf("%q %v, %q %v", first, err1, second, err2)
	}
	if target, _ := store.Find(t.Context(), first); target != "https://receipts.example/first" {
		t.Errorf("the first one now goes to %q", target)
	}
	store.draw = func() string { return "AAAAAAAAAA" }
	if _, err := store.Add(t.Context(), "https://receipts.example/third", 3); err == nil {
		t.Error("it said that it worked, with a code that somebody else has")
	}
}
