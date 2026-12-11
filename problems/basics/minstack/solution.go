// Package minstack — LeetCode 155. Min Stack.
package minstack

// MinStack хранит пары (значение, минимум на этом уровне),
// поэтому GetMin работает за O(1).
type MinStack struct {
	items []item
}

type item struct{ val, min int }

func Constructor() MinStack { return MinStack{} }

func (s *MinStack) Push(val int) {
	m := val
	if n := len(s.items); n > 0 {
		m = min(m, s.items[n-1].min) // встроенная min — с Go 1.21
	}
	s.items = append(s.items, item{val, m})
}

func (s *MinStack) Pop()        { s.items = s.items[:len(s.items)-1] }
func (s *MinStack) Top() int    { return s.items[len(s.items)-1].val }
func (s *MinStack) GetMin() int { return s.items[len(s.items)-1].min }
