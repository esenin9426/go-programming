package groupanagrams

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func normalize(groups [][]string) []string {
	var out []string
	for _, g := range groups {
		g = slices.Clone(g)
		slices.Sort(g)
		out = append(out, strings.Join(g, ","))
	}
	slices.Sort(out)
	return out
}

func TestGroupAnagrams(t *testing.T) {
	in := []string{"eat", "tea", "tan", "ate", "nat", "bat", ""}
	want := []string{"", "ate,eat,tea", "bat", "nat,tan"}
	for name, f := range map[string]func([]string) [][]string{"BySort": BySort, "ByCount": ByCount} {
		if got := normalize(f(in)); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}

// words — 10 000 слов из 8 случайных букв; генератор с фиксированным seed,
// чтобы бенчмарк был воспроизводимым.
func words() []string {
	r := rand.New(rand.NewPCG(1, 2))
	out := make([]string, 10_000)
	for i := range out {
		b := make([]byte, 8)
		for j := range b {
			b[j] = byte('a' + r.IntN(6)) // мало букв — много анаграмм
		}
		out[i] = string(b)
	}
	return out
}

func BenchmarkBySort(b *testing.B) {
	in := words()
	for b.Loop() {
		BySort(in)
	}
}

func BenchmarkByCount(b *testing.B) {
	in := words()
	for b.Loop() {
		ByCount(in)
	}
}
