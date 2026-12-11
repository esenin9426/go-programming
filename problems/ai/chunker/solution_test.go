package chunker

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	got, err := Split("раз два три четыре пять шесть семь", 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"раз два три", "три четыре пять", "пять шесть семь"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
	if _, err := Split("x", 2, 2); err == nil {
		t.Fatal("want error for overlap >= size")
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("Привет, мир", 6); got != "Привет" {
		t.Fatalf("got %q", got)
	}
}
