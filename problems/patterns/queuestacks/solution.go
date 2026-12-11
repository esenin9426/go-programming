// Package queuestacks — LeetCode 232. Implement Queue using Stacks.
//
// Очередь из двух стеков: in принимает новые элементы, out отдаёт старые.
// Когда out пуст, перекладываем в него всё из in — порядок разворачивается,
// и самый старый элемент оказывается сверху. Каждый элемент перекладывается
// один раз, поэтому Push и Pop — O(1) амортизированно.
//
// Стек и очередь обобщённые: одна реализация для любых типов.
package queuestacks

// Stack — обобщённый стек на срезе.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T)    { s.items = append(s.items, v) }
func (s *Stack[T]) Len() int    { return len(s.items) }
func (s *Stack[T]) Empty() bool { return len(s.items) == 0 }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items[len(s.items)-1] = zero // не держим ссылку: иначе GC не соберёт объект
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Queue — очередь на двух стеках.
type Queue[T any] struct{ in, out Stack[T] }

func (q *Queue[T]) Push(v T) { q.in.Push(v) }

func (q *Queue[T]) shift() {
	if q.out.Empty() {
		for !q.in.Empty() {
			v, _ := q.in.Pop()
			q.out.Push(v)
		}
	}
}

func (q *Queue[T]) Pop() (T, bool)  { q.shift(); return q.out.Pop() }
func (q *Queue[T]) Peek() (T, bool) { q.shift(); return q.out.Peek() }
func (q *Queue[T]) Empty() bool     { return q.in.Empty() && q.out.Empty() }
func (q *Queue[T]) Len() int        { return q.in.Len() + q.out.Len() }
