package pubsub

import (
	"context"
	"sync"
	"testing"
	"time"
)

type OrderCreated struct{ ID int }

func TestFanOut(t *testing.T) {
	b := New[OrderCreated]()
	ctx := context.Background()
	c1, cancel1 := b.Subscribe(ctx, 10)
	c2, cancel2 := b.Subscribe(ctx, 10)
	defer cancel1()
	defer cancel2()
	b.Publish(OrderCreated{1})
	b.Publish(OrderCreated{2})
	for _, c := range []<-chan OrderCreated{c1, c2} {
		if (<-c).ID != 1 || (<-c).ID != 2 {
			t.Fatal("порядок событий")
		}
	}
}

func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	b := New[int]()
	slow, cancel := b.Subscribe(context.Background(), 1)
	defer cancel()
	done := make(chan struct{})
	go func() {
		for i := range 100 {
			b.Publish(i)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish заблокировался на медленном подписчике")
	}
	if b.Dropped() != 99 {
		t.Fatal("отброшено", b.Dropped())
	}
	if <-slow != 0 {
		t.Fatal("первое событие должно дойти")
	}
}

func TestUnsubscribeByContext(t *testing.T) {
	b := New[int]()
	ctx, cancel := context.WithCancel(context.Background())
	ch, _ := b.Subscribe(ctx, 1)
	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("ждали закрытый канал")
		}
	case <-time.After(time.Second):
		t.Fatal("канал не закрылся после отмены контекста")
	}
	b.Publish(1) // не должно паниковать
}

func TestConcurrentPublishAndCancel(t *testing.T) {
	b := New[int]()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			ch, cancel := b.Subscribe(context.Background(), 4)
			for range 50 {
				b.Publish(1)
				select {
				case <-ch:
				default:
				}
			}
			cancel()
			cancel() // повторная отписка безопасна
		})
	}
	wg.Wait()
	b.Close()
	b.Close()
}
