//go:build !solution

// Упражнение: обобщённые функции.
//
// Напишите две функции с параметрами типов:
//
//   - GroupBy(xs, key) — группирует элементы среза по ключу, который
//     возвращает функция key. Порядок элементов внутри группы сохраняется.
//   - MaxBy(xs, less) — возвращает максимальный элемент и true, а для пустого
//     среза — нулевое значение и false.
//
// Ключ группы должен быть пригоден для map — подберите ограничение.
package groupby

func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	panic("TODO: реализуйте")
}

func MaxBy[T any](xs []T, less func(a, b T) bool) (T, bool) {
	panic("TODO: реализуйте")
}
