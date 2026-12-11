// Package eventsagg — практическая задача: пакетная запись событий в ClickHouse.
//
// ClickHouse любит редкие большие вставки (тысячи строк), а не частые
// одиночные. Условие: Batcher принимает события из многих горутин и
// сбрасывает их в Sink, когда набралось size штук ИЛИ прошло interval.
// Close() дописывает остаток. Sink — интерфейс, поэтому логика
// тестируется без настоящего ClickHouse.
package eventsagg

import (
	"context"
	"sync"
	"time"
)

type Sink[T any] interface {
	Write(ctx context.Context, batch []T) error
}

type Batcher[T any] struct {
	in       chan T
	sink     Sink[T]
	size     int
	interval time.Duration
	onError  func(error)
	done     chan struct{}
	once     sync.Once
}

func NewBatcher[T any](sink Sink[T], size int, interval time.Duration, onError func(error)) *Batcher[T] {
	b := &Batcher[T]{
		in: make(chan T, size*2), sink: sink, size: size,
		interval: interval, onError: onError, done: make(chan struct{}),
	}
	go b.loop()
	return b
}

// Add блокируется, если буфер полон, — естественный backpressure.
func (b *Batcher[T]) Add(ctx context.Context, v T) error {
	select {
	case b.in <- v:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close закрывает вход и ждёт, пока остаток будет записан.
func (b *Batcher[T]) Close() {
	b.once.Do(func() { close(b.in) })
	<-b.done
}

func (b *Batcher[T]) loop() {
	defer close(b.done)
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	buf := make([]T, 0, b.size)
	flush := func() {
		if len(buf) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := b.sink.Write(ctx, buf); err != nil && b.onError != nil {
			b.onError(err)
		}
		cancel()
		buf = make([]T, 0, b.size) // новый срез: sink мог сохранить ссылку на старый
	}

	for {
		select {
		case v, ok := <-b.in:
			if !ok {
				flush()
				return
			}
			buf = append(buf, v)
			if len(buf) >= b.size {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
