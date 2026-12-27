package other

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errBroken = errors.New("broken")

func TestPatient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start, asked := time.Now(), 0
		err := Patient(t.Context(), 4, 100*time.Millisecond, func(context.Context) error { asked++; return errBroken })
		if asked != 4 || !errors.Is(err, errBroken) {
			t.Errorf("asked %d times, %v", asked, err)
		}
		if took := time.Since(start); took > 700*time.Millisecond {
			t.Errorf("waited %v, and at most 100 + 200 + 400 ms is allowed", took)
		}
		asked = 0
		if err := Patient(t.Context(), 4, 100*time.Millisecond, func(context.Context) error {
			if asked++; asked < 3 {
				return errBroken
			}
			return nil
		}); err != nil || asked != 3 {
			t.Errorf("asked %d times, %v", asked, err)
		}
	})
}

func TestFuse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fuse := &Fuse{Failures: 3, Rest: time.Second}
		asked := 0
		broken := func(context.Context) error { asked++; return errBroken }
		works := func(context.Context) error { asked++; return nil }
		for range 100 {
			fuse.Do(t.Context(), broken)
		}
		if asked != 3 {
			t.Errorf("asked %d times", asked)
		}
		time.Sleep(time.Second)
		for range 100 {
			fuse.Do(t.Context(), broken)
		}
		if asked != 4 {
			t.Errorf("after a rest only one may try, but it was asked %d times", asked-3)
		}
		time.Sleep(time.Second)
		for range 100 {
			if err := fuse.Do(t.Context(), works); err != nil {
				t.Fatal("it works again, but the fuse says ", err)
			}
		}
	})
}

func TestBucket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bucket := &Bucket{PerSecond: 10, Room: 5}
		count := func(tries int) (n int) {
			for range tries {
				if bucket.Allow() {
					n++
				}
			}
			return n
		}
		if n := count(100); n != 5 {
			t.Errorf("%d at once", n)
		}
		time.Sleep(300 * time.Millisecond)
		if n := count(100); n != 3 {
			t.Errorf("%d after 0.3 seconds", n)
		}
		time.Sleep(time.Hour)
		if n := count(100); n != 5 {
			t.Errorf("%d after an hour", n)
		}
	})
}
