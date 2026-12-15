// Package median — LeetCode 295. Find Median from Data Stream.
//
// Медиана потока за O(log n) на добавление и O(1) на запрос: две кучи.
// lo — максимальная куча меньшей половины, hi — минимальная куча большей.
// Размеры отличаются не больше чем на 1, медиана — на вершинах.
//
// Так считают точные перцентили в памяти. Prometheus так не делает: хранить
// все значения на каждый ряд дорого, поэтому гистограмма хранит только
// счётчики по корзинам, а перцентиль оценивается (см. упражнение histquantile).
package median

import "container/heap"

type MedianFinder struct {
	lo maxHeap
	hi minHeap
}

func Constructor() MedianFinder { return MedianFinder{} }

func (m *MedianFinder) AddNum(num int) {
	if m.lo.Len() == 0 || num <= m.lo.IntSlice[0] {
		heap.Push(&m.lo, num)
	} else {
		heap.Push(&m.hi, num)
	}
	// Выравниваем: в lo столько же элементов или на один больше.
	switch {
	case m.lo.Len() > m.hi.Len()+1:
		heap.Push(&m.hi, heap.Pop(&m.lo))
	case m.hi.Len() > m.lo.Len():
		heap.Push(&m.lo, heap.Pop(&m.hi))
	}
}

func (m *MedianFinder) FindMedian() float64 {
	if m.lo.Len() > m.hi.Len() {
		return float64(m.lo.IntSlice[0])
	}
	return (float64(m.lo.IntSlice[0]) + float64(m.hi.IntSlice[0])) / 2
}

// IntSlice — общая часть двух куч; Less у каждой своя.
type IntSlice []int

func (h IntSlice) Len() int      { return len(h) }
func (h IntSlice) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *IntSlice) Push(x any)   { *h = append(*h, x.(int)) }
func (h *IntSlice) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type minHeap struct{ IntSlice }
type maxHeap struct{ IntSlice }

func (h minHeap) Less(i, j int) bool { return h.IntSlice[i] < h.IntSlice[j] }
func (h maxHeap) Less(i, j int) bool { return h.IntSlice[i] > h.IntSlice[j] }
