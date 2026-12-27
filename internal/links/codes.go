package links

import "crypto/rand"

const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// CodeLength is ten, because somebody who tries codes at random should not find a receipt. See part 3 for the sum.
const CodeLength = 10

// Random draws every letter of a code separately, so that one code says nothing about the next.
func Random(length int) string {
	code := make([]byte, 0, length)
	drawn := make([]byte, length+length/4)
	for {
		rand.Read(drawn)
		for _, b := range drawn {
			// 256 is not a multiple of 62. Without this line the first eight letters would come up more often.
			if b >= 4*62 {
				continue
			}
			code = append(code, letters[b%62])
			if len(code) == length {
				return string(code)
			}
		}
	}
}
