//go:build solution

package runes

import "unicode"

func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func CountLetters(s string) int {
	n := 0
	for _, r := range s { // range по строке выдаёт руны
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}
