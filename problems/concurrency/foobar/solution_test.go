package foobar

import (
	"strings"
	"sync"
	"testing"
)

func TestFooBar(t *testing.T) {
	fb := New(5)
	var out strings.Builder // доступ упорядочен каналами, мьютекс не нужен
	var wg sync.WaitGroup
	wg.Go(func() { fb.Bar(func() { out.WriteString("bar") }) })
	wg.Go(func() { fb.Foo(func() { out.WriteString("foo") }) })
	wg.Wait()
	if got, want := out.String(), strings.Repeat("foobar", 5); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
