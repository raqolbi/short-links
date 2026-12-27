// Package three keeps one value on three servers, to see what is possible if the line between them is cut.
// The servers are not real. The rules are.
package three

import (
	"errors"
	"slices"
)

// ErrTooFew says that not enough servers could be reached.
var ErrTooFew = errors.New("not enough servers can be reached")

// Version is a value with a number. The highest number is the newest.
type Version struct {
	Number int
	Value  string
}

// Servers are the servers with what each of them knows, and which of them can reach each other.
type Servers struct {
	Knows []Version
	Reach func(from, to int) bool
	// Write is how many servers must have a new value before we say that it is safe. Read is how many we ask.
	Write, Read int
}

// New gives a number of servers that all know the same.
func New(count, write, read int, value string) *Servers {
	s := &Servers{Knows: make([]Version, count), Reach: func(int, int) bool { return true }, Write: write, Read: read}
	for i := range s.Knows {
		s.Knows[i] = Version{1, value}
	}
	return s
}

// Cut takes a server away from the others.
func (s *Servers) Cut(alone int) {
	s.Reach = func(from, to int) bool { return from == to || from != alone && to != alone }
}

// Heal repairs the line. Then everybody takes over the newest version, as they do in a system like this.
func (s *Servers) Heal() {
	s.Reach = func(int, int) bool { return true }
	newest := s.newest(s.from(0))
	for i := range s.Knows {
		s.Knows[i] = newest
	}
}

// Get asks at one server for the value. That one asks the others that it can reach.
func (s *Servers) Get(at int) (Version, error) {
	near := s.from(at)
	if len(near) < s.Read {
		return Version{}, ErrTooFew
	}
	return s.newest(near[:s.Read]), nil
}

// Set brings a new value to one server. That one passes it on to every other one that it can reach.
func (s *Servers) Set(at int, value string) error {
	near := s.from(at)
	if len(near) < s.Write {
		return ErrTooFew
	}
	next := Version{s.newest(near).Number + 1, value}
	for _, i := range near {
		s.Knows[i] = next
	}
	return nil
}

// from says which servers you can reach from here, yourself first.
func (s *Servers) from(at int) []int {
	near := []int{at}
	for to := range s.Knows {
		if to != at && s.Reach(at, to) {
			near = append(near, to)
		}
	}
	return near
}

func (s *Servers) newest(from []int) Version {
	i := slices.MaxFunc(from, func(a, b int) int { return s.Knows[a].Number - s.Knows[b].Number })
	return s.Knows[i]
}
