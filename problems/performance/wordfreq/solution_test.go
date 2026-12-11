package wordfreq

import (
	"maps"
	"math/rand/v2"
	"strings"
	"testing"
)

const sample = "Горутина — это горутина. Go, GO, go!\nКанал; канал: КАНАЛ?\n"

func TestSameCounts(t *testing.T) {
	want := map[string]int{"горутина": 2, "это": 1, "go": 3, "канал": 3}
	for name, f := range map[string]func(r *strings.Reader) (map[string]int, error){
		"Naive":     func(r *strings.Reader) (map[string]int, error) { return Naive(r) },
		"Streaming": func(r *strings.Reader) (map[string]int, error) { return Streaming(r) },
		"Fast":      func(r *strings.Reader) (map[string]int, error) { return Fast(r) },
	} {
		got, err := f(strings.NewReader(sample))
		if err != nil || !maps.Equal(got, want) {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
}

// corpus — ~2 МБ текста из 300 разных слов, русских и английских.
func corpus() string {
	r := rand.New(rand.NewPCG(1, 2))
	base := strings.Fields("горутина канал мьютекс контекст сервер клиент запрос ответ ошибка тест " +
		"goroutine channel mutex context server client request response error test")
	var vocab []string
	for i := range 300 {
		vocab = append(vocab, base[i%len(base)]+strings.Repeat("ы", i/len(base)))
	}
	var sb strings.Builder
	for sb.Len() < 2<<20 {
		w := vocab[r.IntN(len(vocab))]
		if r.IntN(10) == 0 {
			w = strings.ToUpper(w)
		}
		sb.WriteString(w)
		if r.IntN(12) == 0 {
			sb.WriteString(".\n")
		} else {
			sb.WriteString(" ")
		}
	}
	return sb.String()
}

func TestFastMatchesNaiveOnCorpus(t *testing.T) {
	text := corpus()
	a, _ := Naive(strings.NewReader(text))
	b, _ := Fast(strings.NewReader(text))
	if !maps.Equal(a, b) {
		t.Fatal("Fast и Naive разошлись на большом тексте")
	}
}

func bench(b *testing.B, f func(*strings.Reader) (map[string]int, error)) {
	text := corpus()
	b.SetBytes(int64(len(text))) // покажет пропускную способность в МБ/с
	for b.Loop() {
		if _, err := f(strings.NewReader(text)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNaive(b *testing.B) {
	bench(b, func(r *strings.Reader) (map[string]int, error) { return Naive(r) })
}

func BenchmarkStreaming(b *testing.B) {
	bench(b, func(r *strings.Reader) (map[string]int, error) { return Streaming(r) })
}

func BenchmarkFast(b *testing.B) {
	bench(b, func(r *strings.Reader) (map[string]int, error) { return Fast(r) })
}
