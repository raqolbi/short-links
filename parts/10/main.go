// Part 10: three servers know where a link goes. Then the line to the third one is cut.
package main

import (
	"fmt"

	"github.com/raqolbi/short-links/internal/show"
	"github.com/raqolbi/short-links/internal/three"
)

func main() {
	fmt.Println("Three servers know that the link goes to menu-2026. The line to the third one is cut")
	var rows [][]any
	for _, choice := range []struct {
		name        string
		write, read int
	}{{"everybody answers with what he has", 1, 1}, {"two of the three have to agree", 2, 2}} {
		s := three.New(3, choice.write, choice.read, "menu-2026")
		s.Cut(2)
		first := said(s.Set(0, "menu-2027"))
		third := said(s.Set(2, "closed"))
		atFirst, atThird := read(s, 0), read(s, 2)
		s.Heal()
		rows = append(rows, []any{choice.name, first, third, atFirst, atThird, read(s, 0)})
	}
	show.Table([]string{"the rule", "change at the first", "change at the third", "read at the first", "read at the third", "after the repair"}, rows)

	fmt.Println("\nHow many must have it, and how many do you ask? Three servers, one of them cut off")
	rows = nil
	for _, choice := range [][2]int{{1, 1}, {1, 2}, {2, 1}, {2, 2}, {1, 3}, {3, 1}} {
		s := three.New(3, choice[0], choice[1], "old")
		s.Cut(2)
		_, near := s.Get(0)
		_, far := s.Get(2)
		set := s.Set(0, "new")

		// Change it on one side of the cut and read it on every server. Does anybody still see the old one?
		old := "no"
		for _, side := range []int{0, 2} {
			s := three.New(3, choice[0], choice[1], "old")
			s.Cut(2)
			if s.Set(side, "new") != nil {
				continue
			}
			for at := range 3 {
				if got, err := s.Get(at); err == nil && got.Value == "old" {
					old = "yes"
				}
			}
		}
		rows = append(rows, []any{fmt.Sprint(choice[0]), fmt.Sprint(choice[1]), said(set), said(near), said(far), old})
	}
	show.Table([]string{"write to", "read from", "change it", "read at the first", "read at the third", "can be out of date"}, rows)
}

func said(err error) string {
	if err != nil {
		return "refused"
	}
	return "done"
}

func read(s *three.Servers, at int) string {
	got, err := s.Get(at)
	if err != nil {
		return "refused"
	}
	return got.Value
}
