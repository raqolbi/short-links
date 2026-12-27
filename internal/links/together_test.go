package links

import (
	"os"
	"testing"
)

// On an empty database every server sees that there is no table yet, and wants to make it.
func TestServersThatStartTogether(t *testing.T) {
	store := open(t)
	for range 5 {
		if _, err := store.db.Exec(t.Context(), "DROP TABLE links"); err != nil {
			t.Fatal(err)
		}
		done := make(chan error)
		for range 8 {
			go func() {
				s, err := Open(t.Context(), os.Getenv("DATABASE_URL"))
				if err == nil {
					s.Close()
				}
				done <- err
			}()
		}
		for range 8 {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
	}
}
