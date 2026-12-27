// Package ring divides keys over a number of places, in such a way that hardly anything has to move if there comes one more.
package ring

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
)

// Ring is a circle of numbers. Every place stands at a number of points on it, and a key belongs to the first point after it.
type Ring struct {
	points []point
}

type point struct {
	at    uint64
	place string
}

// New puts every place on the ring so many times.
func New(times int, places ...string) *Ring {
	r := &Ring{}
	for _, place := range places {
		for i := range times {
			r.points = append(r.points, point{Number(fmt.Sprint(place, " ", i)), place})
		}
	}
	slices.SortFunc(r.points, func(a, b point) int { return cmp.Compare(a.at, b.at) })
	return r
}

// Of says where a key belongs.
func (r *Ring) Of(key string) string {
	i, _ := slices.BinarySearchFunc(r.points, Number(key), func(p point, n uint64) int { return cmp.Compare(p.at, n) })
	return r.points[i%len(r.points)].place // past the last one, you are back at the first
}

// Number makes the same number of a text on every computer, today and next year.
func Number(text string) uint64 {
	sum := sha256.Sum256([]byte(text))
	return binary.BigEndian.Uint64(sum[:8])
}
