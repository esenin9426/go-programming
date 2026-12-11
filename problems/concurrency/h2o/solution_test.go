package h2o

import (
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
)

func TestH2O(t *testing.T) {
	const molecules = 50
	atoms := []byte(strings.Repeat("HHO", molecules))
	rand.Shuffle(len(atoms), func(i, j int) { atoms[i], atoms[j] = atoms[j], atoms[i] })

	h := New()
	var mu sync.Mutex
	var out []byte
	emit := func(b byte) func() { return func() { mu.Lock(); out = append(out, b); mu.Unlock() } }

	var wg sync.WaitGroup
	for _, a := range atoms {
		if a == 'H' {
			wg.Go(func() { h.Hydrogen(emit('H')) })
		} else {
			wg.Go(func() { h.Oxygen(emit('O')) })
		}
	}
	wg.Wait()

	for i := 0; i < len(out); i += 3 {
		g := string(out[i : i+3])
		if strings.Count(g, "H") != 2 || strings.Count(g, "O") != 1 {
			t.Fatalf("molecule %d is %q", i/3, g)
		}
	}
}
