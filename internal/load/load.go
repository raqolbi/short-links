// Package load asks something very often and writes down how long every answer took.
package load

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

// Result is what came out of one round.
type Result struct {
	Times  []time.Duration // of the answers that were good, from fast to slow
	Failed int
	Took   time.Duration
}

// PerSecond is how many good answers there were in a second.
func (r Result) PerSecond() float64 { return float64(len(r.Times)) / r.Took.Seconds() }

// At gives a percentile: At(99) is the time within which 99 of every 100 answers came.
func (r Result) At(percent float64) time.Duration {
	if len(r.Times) == 0 {
		return 0
	}
	place := int(math.Ceil(percent*float64(len(r.Times))/100)) - 1
	return r.Times[min(max(place, 0), len(r.Times)-1)]
}

// Workers lets a number of workers ask as fast as they can. Each of them waits for its answer before it asks again.
func Workers(ctx context.Context, workers int, round time.Duration, ask func(context.Context) error) Result {
	var all collected
	start := time.Now()
	var busy sync.WaitGroup
	for range workers {
		busy.Go(func() {
			for ctx.Err() == nil && time.Since(start) < round {
				all.time(ctx, time.Now(), ask)
			}
		})
	}
	busy.Wait()
	return all.result(time.Since(start))
}

// Visitors lets visitors come in at random moments, so many per second on average. They do not wait for each other.
// The clock of a visitor starts at the moment that he wanted to come in.
func Visitors(ctx context.Context, perSecond float64, round time.Duration, ask func(context.Context) error) Result {
	var all collected
	start := time.Now()
	var busy sync.WaitGroup
	for at := time.Duration(0); at < round && ctx.Err() == nil; at += time.Duration(rand.ExpFloat64() / perSecond * float64(time.Second)) {
		time.Sleep(time.Until(start.Add(at)))
		busy.Go(func() { all.time(ctx, start.Add(at), ask) })
	}
	busy.Wait()
	return all.result(time.Since(start))
}

type collected struct {
	mu     sync.Mutex
	times  []time.Duration
	failed int
}

func (c *collected) time(ctx context.Context, start time.Time, ask func(context.Context) error) {
	err := ask(ctx)
	took := time.Since(start)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.failed++
		return
	}
	c.times = append(c.times, took)
}

func (c *collected) result(took time.Duration) Result {
	slices.Sort(c.times)
	return Result{c.times, c.failed, took}
}
