// Package ratelimit — token bucket на каждый ключ API.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

// Limiter: у каждого ключа ведро на rpm жетонов, которое наполняется
// равномерно (rpm/60 в секунду). Запрос забирает жетон; нет жетона — 429.
type Limiter struct {
	mu      sync.Mutex
	now     func() time.Time
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func New(now func() time.Time) *Limiter {
	return &Limiter{now: now, buckets: map[string]*bucket{}}
}

// Allow забирает жетон. Если жетона нет, возвращает, через сколько он появится
// (для заголовка Retry-After).
func (l *Limiter) Allow(key string, rpm int) (bool, time.Duration) {
	if rpm <= 0 {
		return false, time.Minute
	}
	rate := float64(rpm) / 60 // жетонов в секунду
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(rpm), last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(float64(rpm), b.tokens+now.Sub(b.last).Seconds()*rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / rate * float64(time.Second))
	return false, wait
}

// Sweep удаляет ведра, которые давно полны: иначе map растёт с каждым ключом
// навсегда. Вызывается по таймеру.
func (l *Limiter) Sweep(idle time.Duration) int {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for k, b := range l.buckets {
		if now.Sub(b.last) > idle {
			delete(l.buckets, k)
			n++
		}
	}
	return n
}
