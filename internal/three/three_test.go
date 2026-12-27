package three

import (
	"errors"
	"math/rand/v2"
	"testing"
)

// If a write reaches so many servers, and a read asks so many that the two together are more than there are,
// at least one server has seen both. So you never get an old value, whatever is cut.
func TestMoreThanHalfNeverGivesAnOldValue(t *testing.T) {
	for round := range 2000 {
		s := New(5, 3, 3, "first")
		last := "first"
		dice := rand.New(rand.NewPCG(uint64(round), 1))
		for i := range 40 {
			switch at := dice.IntN(5); dice.IntN(4) {
			case 0: // a random part of the servers cannot reach the rest
				side := dice.IntN(32)
				s.Reach = func(from, to int) bool { return side>>from&1 == side>>to&1 }
			case 1:
				value := string(rune('a' + i))
				if err := s.Set(at, value); err == nil {
					last = value
				}
			default:
				if got, err := s.Get(at); err == nil && got.Value != last {
					t.Fatalf("round %d: %q, but the last one that was safe is %q", round, got.Value, last)
				}
			}
		}
	}
}

func TestOneIsEnoughGivesAnOldValue(t *testing.T) {
	s := New(3, 1, 1, "old")
	s.Cut(2)
	if err := s.Set(0, "new"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(2); err != nil || got.Value != "old" {
		t.Errorf("%v, %v", got, err)
	}
}

func TestAloneYouMayNotDecide(t *testing.T) {
	s := New(3, 2, 2, "old")
	s.Cut(2)
	if err := s.Set(2, "mine"); !errors.Is(err, ErrTooFew) {
		t.Errorf("set: %v", err)
	}
	if _, err := s.Get(2); !errors.Is(err, ErrTooFew) {
		t.Errorf("get: %v", err)
	}
	if err := s.Set(0, "ours"); err != nil {
		t.Errorf("two can still decide: %v", err)
	}
}
