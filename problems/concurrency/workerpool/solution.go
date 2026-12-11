// Package workerpool — практическая задача: пул воркеров с context и ошибками.
//
// Условие: обработать задачи jobs функцией fn не более чем в n горутинах.
// Результаты вернуть в исходном порядке. При первой ошибке отменить
// остальную работу и вернуть эту ошибку. Уважать отмену внешнего ctx.
package workerpool

import (
	"context"
	"sync"
)

func Map[In, Out any](ctx context.Context, n int, jobs []In, fn func(context.Context, In) (Out, error)) ([]Out, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([]Out, len(jobs))
	idx := make(chan int)
	var wg sync.WaitGroup

	for range n {
		wg.Go(func() {
			for i := range idx {
				out, err := fn(ctx, jobs[i])
				if err != nil {
					cancel(err) // первая ошибка «побеждает», остальные игнорируются
					return
				}
				results[i] = out // каждый индекс пишет ровно один воркер — гонки нет
			}
		})
	}

feed:
	for i := range jobs {
		select {
		case idx <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(idx)
	wg.Wait()

	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return results, nil
}
