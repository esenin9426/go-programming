package fizzbuzz

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	fb := New(15)
	var out []string // печать всегда под fb.mu, гонки нет
	var wg sync.WaitGroup
	wg.Go(func() { fb.Fizz(func() { out = append(out, "fizz") }) })
	wg.Go(func() { fb.Buzz(func() { out = append(out, "buzz") }) })
	wg.Go(func() { fb.FizzBuzz(func() { out = append(out, "fizzbuzz") }) })
	wg.Go(func() { fb.Number(func(i int) { out = append(out, strconv.Itoa(i)) }) })
	wg.Wait()
	want := "1,2,fizz,4,buzz,fizz,7,8,fizz,buzz,11,fizz,13,14,fizzbuzz"
	if got := strings.Join(out, ","); got != want {
		t.Fatalf("got %s", got)
	}
}
