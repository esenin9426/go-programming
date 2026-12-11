//go:build !solution

// Упражнение: параллельная обработка с ограничением и отменой.
//
// Напишите Map(ctx, in, workers, f): применяет f к каждому элементу in,
// одновременно выполняя не больше workers вызовов.
//
//   - Результат — срез той же длины и в том же порядке, что и in.
//   - Если какой-то вызов f вернул ошибку, Map возвращает первую ошибку,
//     а остальные вызовы получают отменённый контекст.
//   - Если ctx отменён снаружи, Map возвращает ctx.Err().
//   - После возврата из Map не должно остаться работающих горутин.
//
// Подсказка: errgroup из стандартной библиотеки нет, но есть sync.WaitGroup,
// context.WithCancelCause и семафор на буферизованном канале.
package parallelmap

import "context"

func Map[T, U any](ctx context.Context, in []T, workers int, f func(context.Context, T) (U, error)) ([]U, error) {
	panic("TODO: реализуйте")
}
