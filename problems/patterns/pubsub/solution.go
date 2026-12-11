// Package pubsub — шина событий (паттерн «наблюдатель») на каналах.
//
// Подписчик получает канал событий. Медленный подписчик не должен
// тормозить публикацию для остальных: у каждого свой буфер, и если он
// переполнен, событие для этого подписчика отбрасывается и считается.
// Отписка — через функцию cancel или отмену контекста.
package pubsub

import (
	"context"
	"sync"
	"sync/atomic"
)

type Bus[E any] struct {
	mu      sync.RWMutex
	subs    map[*sub[E]]struct{}
	closed  bool
	dropped atomic.Int64
}

type sub[E any] struct {
	ch chan E
}

func New[E any]() *Bus[E] { return &Bus[E]{subs: map[*sub[E]]struct{}{}} }

// Subscribe возвращает канал событий и функцию отписки. Канал закрывается
// при отписке, отмене ctx или закрытии шины.
func (b *Bus[E]) Subscribe(ctx context.Context, buffer int) (<-chan E, func()) {
	s := &sub[E]{ch: make(chan E, buffer)}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		close(s.ch)
		return s.ch, func() {}
	}
	b.subs[s] = struct{}{}
	b.mu.Unlock()

	cancel := func() {
		b.mu.Lock()
		if _, ok := b.subs[s]; ok {
			delete(b.subs, s)
			close(s.ch) // под блокировкой: Publish не пишет в закрытый канал
		}
		b.mu.Unlock()
	}
	stop := context.AfterFunc(ctx, cancel)
	return s.ch, func() { stop(); cancel() }
}

// Publish рассылает событие всем подписчикам, никого не дожидаясь.
func (b *Bus[E]) Publish(e E) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for s := range b.subs {
		select {
		case s.ch <- e:
		default:
			b.dropped.Add(1) // буфер подписчика полон
		}
	}
}

// Dropped — сколько доставок отброшено из-за медленных подписчиков.
func (b *Bus[E]) Dropped() int64 { return b.dropped.Load() }

// Close закрывает каналы всех подписчиков.
func (b *Bus[E]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for s := range b.subs {
		close(s.ch)
		delete(b.subs, s)
	}
}
