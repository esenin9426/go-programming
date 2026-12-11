package ratelimiter

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAllowWithFakeClock(t *testing.T) {
	now := time.Unix(0, 0)
	l := New(2, 3, func() time.Time { return now })
	for i := range 3 {
		if !l.Allow() {
			t.Fatalf("burst request %d rejected", i)
		}
	}
	if l.Allow() {
		t.Fatal("4th request should be rejected")
	}
	now = now.Add(500 * time.Millisecond) // +1 токен при rate=2
	if !l.Allow() || l.Allow() {
		t.Fatal("expected exactly one token after 500ms")
	}
}

func TestWaitRespectsContext(t *testing.T) {
	l := New(0.001, 1, nil)
	l.Allow()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}
