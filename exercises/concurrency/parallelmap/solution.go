//go:build solution

package parallelmap

import (
	"context"
	"sync"
)

func Map[T, U any](ctx context.Context, in []T, workers int, f func(context.Context, T) (U, error)) ([]U, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	out := make([]U, len(in))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
loop:
	for i, x := range in {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		wg.Go(func() {
			defer func() { <-sem }()
			u, err := f(ctx, x)
			if err != nil {
				cancel(err) // первая причина сохраняется, остальные игнорируются
				return
			}
			out[i] = u // каждая горутина пишет в свой индекс — гонки нет
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return out, nil
}
