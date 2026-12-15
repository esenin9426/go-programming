// Package minstack — LeetCode 155. Min Stack: Push, Pop, Top и GetMin за O(1).
//
// Рядом с каждым элементом храним минимум на момент его добавления, тогда
// после Pop предыдущий минимум не нужно искать заново.
//
// Тесты показывают дифференциальный фаззинг: фаззер генерирует случайные
// последовательности операций, и результат сравнивается с наивной, заведомо
// правильной реализацией (минимум перебором). Так проверяют оптимизированный
// код: кэши, индексы, собственные структуры данных.
package minstack

type entry struct{ val, min int }

type MinStack struct{ items []entry }

func Constructor() MinStack { return MinStack{} }

func (s *MinStack) Push(val int) {
	m := val
	if n := len(s.items); n > 0 && s.items[n-1].min < m {
		m = s.items[n-1].min
	}
	s.items = append(s.items, entry{val, m})
}

func (s *MinStack) Pop()        { s.items = s.items[:len(s.items)-1] }
func (s *MinStack) Top() int    { return s.items[len(s.items)-1].val }
func (s *MinStack) GetMin() int { return s.items[len(s.items)-1].min }
func (s *MinStack) Len() int    { return len(s.items) }
