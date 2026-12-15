package histquantile

import (
	"math"
	"testing"
)

var inf = math.Inf(1)

// Время ответа: 50 запросов до 100 мс, 40 — от 100 до 500 мс,
// 9 — от 0,5 до 1 с и 1 запрос медленнее секунды.
var latency = []Bucket{{0.1, 50}, {0.5, 90}, {1, 99}, {inf, 100}}

func TestQuantile(t *testing.T) {
	cases := []struct {
		q    float64
		want float64
	}{
		{0.5, 0.1},              // rank 50 — ровно верх первой корзины
		{0.25, 0.05},            // половина первой корзины: интерполяция от 0
		{0.7, 0.3},              // rank 70: 0.1 + 0.4 * (20/40)
		{0.9, 0.5},              // rank 90
		{0.95, 0.5 + 0.5*5.0/9}, // rank 95: 0.5 + 0.5 * (5/9)
		{0.995, 1},              // rank 99.5 попадает в +Inf → граница предыдущей
		{1, 1},                  // то же
		{0, 0},                  // rank 0 → первая корзина, начало
	}
	for _, c := range cases {
		got := Quantile(c.q, latency)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Quantile(%v) = %v, want %v", c.q, got, c.want)
		}
	}
}

func TestSpecial(t *testing.T) {
	if !math.IsInf(Quantile(-0.1, latency), -1) || !math.IsInf(Quantile(1.1, latency), 1) {
		t.Error("q вне [0, 1]")
	}
	for name, b := range map[string][]Bucket{
		"нет корзин":     nil,
		"одна корзина":   {{inf, 10}},
		"нет +Inf":       {{0.1, 1}, {1, 2}},
		"нет наблюдений": {{0.1, 0}, {inf, 0}},
	} {
		if got := Quantile(0.5, b); !math.IsNaN(got) {
			t.Errorf("%s: %v, want NaN", name, got)
		}
	}
	if !math.IsNaN(Quantile(math.NaN(), latency)) {
		t.Error("q = NaN")
	}
	// Отрицательные границы: первая корзина с Le <= 0 не интерполируется от нуля.
	neg := []Bucket{{-1, 10}, {1, 20}, {inf, 20}}
	if got := Quantile(0.25, neg); got != -1 {
		t.Errorf("отрицательная граница: %v, want -1", got)
	}
	if got := Quantile(0.75, neg); math.Abs(got-0) > 1e-9 {
		t.Errorf("между -1 и 1: %v, want 0", got)
	}
}

func FuzzMonotonic(f *testing.F) {
	f.Add(uint8(10), uint8(20), uint8(5), 0.3, 0.6)
	f.Fuzz(func(t *testing.T, a, b, c uint8, q1, q2 float64) {
		if q1 < 0 || q2 > 1 || q1 > q2 || math.IsNaN(q1) || math.IsNaN(q2) {
			return
		}
		bs := []Bucket{{0.1, float64(a)}, {1, float64(a) + float64(b)}, {inf, float64(a) + float64(b) + float64(c)}}
		x, y := Quantile(q1, bs), Quantile(q2, bs)
		if math.IsNaN(x) {
			return
		}
		// Больший квантиль не меньше меньшего и не выходит за конечные границы.
		if x > y || x < 0 || y > 1 {
			t.Fatalf("q%v=%v q%v=%v для %v", q1, x, q2, y, bs)
		}
	})
}
