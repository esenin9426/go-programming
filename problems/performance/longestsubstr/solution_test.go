package longestsubstr

import (
	"math/rand/v2"
	"testing"
)

func TestLongest(t *testing.T) {
	tests := map[string]int{"abcabcbb": 3, "bbbbb": 1, "pwwkew": 3, "": 0, " ": 1, "dvdf": 3, "abba": 2, "tmmzuxt": 5}
	for in, want := range tests {
		if got := WithMap(in); got != want {
			t.Errorf("WithMap(%q) = %d, want %d", in, got, want)
		}
		if got := WithArray(in); got != want {
			t.Errorf("WithArray(%q) = %d, want %d", in, got, want)
		}
	}
}

func FuzzSameAnswer(f *testing.F) {
	f.Add("abcabcbb")
	f.Fuzz(func(t *testing.T, s string) {
		if a, b := WithMap(s), WithArray(s); a != b {
			t.Errorf("%q: map=%d array=%d", s, a, b)
		}
	})
}

func input() string {
	r := rand.New(rand.NewPCG(1, 2))
	b := make([]byte, 100_000)
	for i := range b {
		b[i] = byte(' ' + r.IntN(95))
	}
	return string(b)
}

func BenchmarkWithMap(b *testing.B) {
	s := input()
	for b.Loop() {
		WithMap(s)
	}
}

func BenchmarkWithArray(b *testing.B) {
	s := input()
	for b.Loop() {
		WithArray(s)
	}
}
