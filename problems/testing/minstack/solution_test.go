package minstack

import (
	"slices"
	"testing"
)

func TestLeetCodeExample(t *testing.T) {
	s := Constructor()
	s.Push(-2)
	s.Push(0)
	s.Push(-3)
	if s.GetMin() != -3 {
		t.Fatal("GetMin != -3")
	}
	s.Pop()
	if s.Top() != 0 || s.GetMin() != -2 {
		t.Fatalf("Top=%d GetMin=%d", s.Top(), s.GetMin())
	}
}

// naive — эталон: медленно, но очевидно правильно.
type naive []int

func (n *naive) push(v int) { *n = append(*n, v) }
func (n *naive) pop()       { *n = (*n)[:len(*n)-1] }

// FuzzAgainstNaive: каждый байт ops — операция. Чётный — Push(значение),
// нечётный — Pop (если стек не пуст). После каждой операции Top и GetMin
// должны совпасть с наивной версией.
func FuzzAgainstNaive(f *testing.F) {
	f.Add([]byte{4, 2, 8, 1, 6, 1, 1})
	f.Add([]byte{0, 0, 0, 1, 1})
	f.Add([]byte{200, 100, 50, 1, 25, 1, 1, 1})
	f.Fuzz(func(t *testing.T, ops []byte) {
		s := Constructor()
		var ref naive
		for i, op := range ops {
			if op%2 == 0 {
				v := int(op) - 128 // и отрицательные значения
				s.Push(v)
				ref.push(v)
			} else if len(ref) > 0 {
				s.Pop()
				ref.pop()
			}
			if s.Len() != len(ref) {
				t.Fatalf("op %d: Len=%d, want %d", i, s.Len(), len(ref))
			}
			if len(ref) == 0 {
				continue
			}
			if s.Top() != ref[len(ref)-1] || s.GetMin() != slices.Min(ref) {
				t.Fatalf("op %d: Top=%d GetMin=%d, want %d %d (стек %v)", i, s.Top(), s.GetMin(), ref[len(ref)-1], slices.Min(ref), ref)
			}
		}
	})
}
