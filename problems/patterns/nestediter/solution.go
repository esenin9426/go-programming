// Package nestediter — LeetCode 341. Flatten Nested List Iterator.
//
// Вложенный список вида [1,[4,[6]]] нужно обойти как плоский: 1, 4, 6.
// На LeetCode требуют класс с методами Next/HasNext. В Go для обхода есть
// встроенный механизм — итераторы iter.Seq (Go 1.23): функция-генератор
// с рекурсией вместо явного стека, а остановка обхода (break у
// вызывающего) приходит как false из yield.
//
// Elem — обобщённый: вложенный список чего угодно.
package nestediter

import "iter"

// Elem — либо значение, либо вложенный список.
type Elem[T any] struct {
	Value  T
	List   []Elem[T]
	IsList bool
}

func V[T any](v T) Elem[T]           { return Elem[T]{Value: v} }
func L[T any](xs ...Elem[T]) Elem[T] { return Elem[T]{List: xs, IsList: true} }

// All возвращает итератор по всем значениям в порядке обхода в глубину.
func All[T any](xs []Elem[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		walk(xs, yield)
	}
}

// walk возвращает false, если потребитель прервал обход.
func walk[T any](xs []Elem[T], yield func(T) bool) bool {
	for _, e := range xs {
		if e.IsList {
			if !walk(e.List, yield) {
				return false
			}
		} else if !yield(e.Value) {
			return false
		}
	}
	return true
}

// Iterator — интерфейс в стиле LeetCode поверх того же итератора: iter.Pull
// превращает «push»-итератор в «pull» с функциями next и stop.
type Iterator[T any] struct {
	next    func() (T, bool)
	stop    func()
	peek    T
	hasPeek bool
}

func NewIterator[T any](xs []Elem[T]) *Iterator[T] {
	next, stop := iter.Pull(All(xs))
	it := &Iterator[T]{next: next, stop: stop}
	it.peek, it.hasPeek = next()
	return it
}

func (it *Iterator[T]) HasNext() bool { return it.hasPeek }

func (it *Iterator[T]) Next() T {
	v := it.peek
	it.peek, it.hasPeek = it.next()
	return v
}

// Close освобождает ресурсы iter.Pull, если обход прерван досрочно.
func (it *Iterator[T]) Close() { it.stop() }
