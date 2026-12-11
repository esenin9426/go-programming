package runes

import "testing"

func TestReverse(t *testing.T) {
	for in, want := range map[string]string{
		"":           "",
		"Go!":        "!oG",
		"привет":     "тевирп",
		"Hello, мир": "рим ,olleH",
		"日本語":        "語本日",
	} {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCountLetters(t *testing.T) {
	for in, want := range map[string]int{
		"":             0,
		"Go 1.27":      2,
		"Привет, мир!": 9,
		"日本語 ok":       5,
	} {
		if got := CountLetters(in); got != want {
			t.Errorf("CountLetters(%q) = %d, want %d", in, got, want)
		}
	}
}
