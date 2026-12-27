package ring

import (
	"fmt"
	"testing"
)

func TestOnlyWhatGoesToTheNewOneMoves(t *testing.T) {
	before, after := New(200, "a", "b", "c", "d"), New(200, "a", "b", "c", "d", "e")
	moved := 0
	count := map[string]int{}
	for i := range 100_000 {
		key := fmt.Sprint("key ", i)
		from, to := before.Of(key), after.Of(key)
		count[to]++
		if from == to {
			continue
		}
		if to != "e" {
			t.Fatalf("%s moved from %s to %s", key, from, to)
		}
		moved++
	}
	if moved < 15_000 || moved > 25_000 {
		t.Errorf("%d of 100,000 moved", moved)
	}
	for place, n := range count {
		if n < 15_000 || n > 25_000 {
			t.Errorf("%s has %d", place, n)
		}
	}
}

func TestAlwaysTheSame(t *testing.T) {
	a, b := New(100, "a", "b", "c"), New(100, "c", "a", "b")
	for i := range 1000 {
		if key := fmt.Sprint(i); a.Of(key) != b.Of(key) {
			t.Fatalf("%s depends on the order in which the places were named", key)
		}
	}
	// If this changes, every link is suddenly somewhere else.
	if place := a.Of("8fK2p9QxLm"); place != New(100, "a", "b", "c").Of("8fK2p9QxLm") {
		t.Error(place)
	}
}
