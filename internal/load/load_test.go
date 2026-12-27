package load

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAt(t *testing.T) {
	var r Result
	for i := 1; i <= 1000; i++ {
		r.Times = append(r.Times, time.Duration(i)*time.Millisecond)
	}
	for percent, want := range map[float64]time.Duration{50: 500, 99: 990, 99.9: 999, 100: 1000} {
		if got := r.At(percent); got != want*time.Millisecond {
			t.Errorf("At(%v) = %v", percent, got)
		}
	}
}

func TestVisitorsDoNotWaitForEachOther(t *testing.T) {
	slow := func(context.Context) error { time.Sleep(50 * time.Millisecond); return nil }
	r := Visitors(t.Context(), 400, 500*time.Millisecond, slow)
	if n := len(r.Times); n < 120 || n > 290 {
		t.Errorf("%d visitors in half a second, expected about 200", n)
	}
	if r.At(50) > 80*time.Millisecond {
		t.Errorf("they waited for each other: %v", r.At(50))
	}
}

func TestFailuresAreCounted(t *testing.T) {
	r := Workers(t.Context(), 2, 20*time.Millisecond, func(context.Context) error { time.Sleep(time.Millisecond); return errors.New("no") })
	if len(r.Times) != 0 || r.Failed < 10 {
		t.Errorf("%d good, %d failed", len(r.Times), r.Failed)
	}
}
