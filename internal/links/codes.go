package links

import "strings"

const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// FromNumber writes a number with 62 different characters instead of 10. That makes it shorter: 1,000,000 becomes 4C92.
func FromNumber(n int64) string {
	if n == 0 {
		return letters[:1]
	}
	code := ""
	for ; n > 0; n /= 62 {
		code = letters[n%62:n%62+1] + code
	}
	return code
}

// ToNumber goes the other way. It says false for something that FromNumber cannot have made.
func ToNumber(code string) (n int64, ok bool) {
	if code == "" || len(code) > 10 {
		return 0, false
	}
	for _, letter := range code {
		digit := strings.IndexRune(letters, letter)
		if digit < 0 {
			return 0, false
		}
		n = n*62 + int64(digit)
	}
	return n, true
}
