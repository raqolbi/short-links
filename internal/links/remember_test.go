package links

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// slow is a store that needs a moment and counts how often it is asked.
type slow struct {
	asked atomic.Int64
	fail  error
}

func (s *slow) Add(context.Context, string, int) (string, error) { return "", errors.New("not here") }

func (s *slow) Find(ctx context.Context, code string) (string, error) {
	n := s.asked.Add(1)
	time.Sleep(20 * time.Millisecond)
	return fmt.Sprint(code, " answer ", n), s.fail
}

func TestAThousandAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &slow{}
		links := Remember(store, NewCache(100, time.Minute))
		var all sync.WaitGroup
		for range 1000 {
			all.Go(func() {
				if target, err := links.Find(t.Context(), "promo"); err != nil || target != "promo answer 1" {
					t.Errorf("%q, %v", target, err)
				}
			})
		}
		all.Wait()
		if n := store.asked.Load(); n != 1 {
			t.Errorf("the store was asked %d times", n)
		}

		time.Sleep(59 * time.Second)
		if target, _ := links.Find(t.Context(), "promo"); target != "promo answer 1" {
			t.Errorf("after 59 seconds: %q", target)
		}
		time.Sleep(2 * time.Second)
		if target, _ := links.Find(t.Context(), "promo"); target != "promo answer 2" {
			t.Errorf("after a minute: %q", target)
		}
	})
}

func TestTheOthersStillGetAnAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		links := Remember(&slow{}, NewCache(100, time.Minute))
		first, leave := context.WithCancel(t.Context())
		go links.Find(first, "promo")
		synctest.Wait()
		leave()
		if target, err := links.Find(t.Context(), "promo"); err != nil || target != "promo answer 1" {
			t.Errorf("%q, %v", target, err)
		}
	})
}

func TestAMistakeIsNotRemembered(t *testing.T) {
	store := &slow{fail: errors.New("broken")}
	links := Remember(store, NewCache(100, time.Minute))
	links.Find(t.Context(), "promo")
	store.fail = nil
	if target, err := links.Find(t.Context(), "promo"); err != nil || target != "promo answer 2" {
		t.Errorf("%q, %v", target, err)
	}
}

func TestTheOldestGoes(t *testing.T) {
	cache := NewCache(2, time.Minute)
	cache.Put("a", "1")
	cache.Put("b", "2")
	cache.Get("a")
	cache.Put("c", "3")
	for code, want := range map[string]bool{"a": true, "b": false, "c": true} {
		if _, ok := cache.Get(code); ok != want {
			t.Errorf("%s: %v", code, ok)
		}
	}
	cache.Drop("a")
	if _, ok := cache.Get("a"); ok {
		t.Error("a is still there")
	}
}
