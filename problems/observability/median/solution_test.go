package median

import (
	"slices"
	"testing"
)

func TestLeetCode(t *testing.T) {
	m := Constructor()
	m.AddNum(1)
	m.AddNum(2)
	if got := m.FindMedian(); got != 1.5 {
		t.Fatalf("got %v, want 1.5", got)
	}
	m.AddNum(3)
	if got := m.FindMedian(); got != 2 {
		t.Fatalf("got %v, want 2", got)
	}
}

// Дифференциальный фаззинг против сортировки.
func FuzzAgainstSort(f *testing.F) {
	f.Add([]byte{5, 1, 9, 3, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		m := Constructor()
		var all []int
		for _, b := range data {
			v := int(int8(b)) // и отрицательные
			m.AddNum(v)
			all = append(all, v)
			s := slices.Sorted(slices.Values(all))
			n := len(s)
			want := float64(s[n/2])
			if n%2 == 0 {
				want = (float64(s[n/2-1]) + float64(s[n/2])) / 2
			}
			if got := m.FindMedian(); got != want {
				t.Fatalf("после %v: %v, want %v", all, got, want)
			}
		}
	})
}
