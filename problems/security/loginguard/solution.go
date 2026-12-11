// Package loginguard — защита входа от перебора паролей.
//
// После MaxFailures неудачных попыток за Window вход для этого ключа
// блокируется на Lockout. Ключ — обычно «логин» и отдельно «IP»: по логину
// защищаемся от подбора пароля к одной учётке, по IP — от перебора многих
// учёток с одного адреса (credential stuffing).
//
// Успешный вход сбрасывает счётчик. Устаревшие записи удаляются, чтобы
// атакующий не мог раздуть память миллионом выдуманных логинов.
package loginguard

import (
	"sync"
	"time"
)

type Guard struct {
	MaxFailures int
	Window      time.Duration
	Lockout     time.Duration
	Now         func() time.Time

	mu      sync.Mutex
	entries map[string]*entry
}

type entry struct {
	failures    int
	first       time.Time // начало окна
	lockedUntil time.Time
}

func New(maxFailures int, window, lockout time.Duration) *Guard {
	return &Guard{MaxFailures: maxFailures, Window: window, Lockout: lockout, Now: time.Now, entries: map[string]*entry{}}
}

// Allowed сообщает, можно ли сейчас пробовать войти, и сколько ждать, если нет.
func (g *Guard) Allowed(key string) (bool, time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e := g.entries[key]
	if e == nil {
		return true, 0
	}
	if now := g.Now(); now.Before(e.lockedUntil) {
		return false, e.lockedUntil.Sub(now)
	}
	return true, 0
}

func (g *Guard) Failure(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.Now()
	e := g.entries[key]
	if e == nil || now.Sub(e.first) > g.Window {
		e = &entry{first: now}
		g.entries[key] = e
	}
	e.failures++
	if e.failures >= g.MaxFailures {
		e.lockedUntil = now.Add(g.Lockout)
		e.failures = 0
		e.first = now
	}
	if len(g.entries) > 10_000 {
		g.cleanup(now)
	}
}

func (g *Guard) Success(key string) {
	g.mu.Lock()
	delete(g.entries, key)
	g.mu.Unlock()
}

func (g *Guard) cleanup(now time.Time) {
	for k, e := range g.entries {
		if now.Sub(e.first) > g.Window && !now.Before(e.lockedUntil) {
			delete(g.entries, k)
		}
	}
}

func (g *Guard) Len() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.entries)
}
