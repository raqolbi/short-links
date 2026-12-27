package links

import (
	"strings"
	"testing"
)

func TestRandom(t *testing.T) {
	count := map[rune]int{}
	seen := map[string]bool{}
	for range 100_000 {
		code := Random(CodeLength)
		if len(code) != CodeLength || seen[code] {
			t.Fatalf("%q is too short, too long, or a double", code)
		}
		seen[code] = true
		for _, letter := range code {
			count[letter]++
		}
	}
	// A million letters over 62 kinds: about 16,129 of each. If one kind is favoured, it shows.
	for _, letter := range letters {
		if n := count[letter]; n < 15_400 || n > 16_900 {
			t.Errorf("%c came up %d times", letter, n)
		}
	}
	if len(count) != 62 || strings.Count(letters, "") != 63 {
		t.Errorf("%d kinds of letters", len(count))
	}
}
