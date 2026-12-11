//go:build !solution

// Упражнение: обобщённое множество с итератором.
//
// Реализуйте Set[T] — множество значений любого сравнимого типа:
//
//   - Of(xs...) — множество из элементов (повторы схлопываются);
//   - Add, Has, Len;
//   - Union и Intersect возвращают новое множество, не меняя исходные;
//   - All() возвращает итератор iter.Seq[T] по элементам, чтобы работало
//     `for v := range s.All()` и `slices.Sorted(s.All())`. Порядок любой,
//     но итератор обязан остановиться, если yield вернул false.
//
// Нулевое значение Set[T]{} должно быть готово к работе: Add на нём не
// должен паниковать (подсказка: map создаётся лениво).
package genericset

import "iter"

type Set[T comparable] struct {
	// добавьте поля
}

func Of[T comparable](xs ...T) Set[T] {
	panic("TODO: реализуйте")
}

func (s *Set[T]) Add(v T) {
	panic("TODO: реализуйте")
}

func (s Set[T]) Has(v T) bool {
	panic("TODO: реализуйте")
}

func (s Set[T]) Len() int {
	panic("TODO: реализуйте")
}

func (s Set[T]) Union(o Set[T]) Set[T] {
	panic("TODO: реализуйте")
}

func (s Set[T]) Intersect(o Set[T]) Set[T] {
	panic("TODO: реализуйте")
}

func (s Set[T]) All() iter.Seq[T] {
	panic("TODO: реализуйте")
}
