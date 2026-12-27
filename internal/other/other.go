// Package other talks to a service that belongs to somebody else: it says whether an address is safe.
// It may be slow, it may be away, and we have to go on in both cases.
package other

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// ErrAway says that we did not even ask, because it has been failing all the time.
var ErrAway = errors.New("the other side is away, not asked")

// Patient asks again if it does not work, and waits longer each time. Between two tries it waits a random time,
// so that all those who failed at the same moment do not come back at the same moment.
func Patient(ctx context.Context, tries int, first time.Duration, ask func(context.Context) error) error {
	wait := first
	for try := 1; ; try++ {
		err := ask(ctx)
		if err == nil || try == tries || errors.Is(err, ErrAway) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(rand.N(wait)):
		}
		wait *= 2
	}
}

// Fuse stops asking after a number of failures in a row. After a while it lets one question through, to see if things are better.
type Fuse struct {
	Failures int
	Rest     time.Duration

	mu     sync.Mutex
	row    int
	closed time.Time // nobody is let through before this moment
}

func (f *Fuse) Do(ctx context.Context, ask func(context.Context) error) error {
	f.mu.Lock()
	if time.Now().Before(f.closed) {
		f.mu.Unlock()
		return ErrAway
	}
	if f.row >= f.Failures {
		f.closed = time.Now().Add(f.Rest) // this one may try, the others wait to see how it goes
	}
	f.mu.Unlock()

	err := ask(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()
	if err == nil {
		f.row, f.closed = 0, time.Time{}
		return nil
	}
	if f.row++; f.row >= f.Failures {
		f.closed = time.Now().Add(f.Rest)
	}
	return err
}

// Bucket lets so many through per second, and a few more if it has been quiet for a while.
type Bucket struct {
	PerSecond float64
	Room      float64

	mu     sync.Mutex
	tokens float64
	last   time.Time
}

// Allow takes one token out of the bucket, or says no.
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if b.last.IsZero() {
		b.tokens = b.Room
	} else {
		b.tokens = min(b.Room, b.tokens+now.Sub(b.last).Seconds()*b.PerSecond)
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
