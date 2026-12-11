// Package balancer — выбор бэкенда для балансировщика нагрузки.
//
// Round-robin по живым бэкендам: Next возвращает следующий живой по кругу,
// пропуская помеченные как упавшие. Вызывается из множества горутин
// (каждый запрос — своя горутина), поэтому всё на атомиках, без мьютекса
// на горячем пути.
package balancer

import (
	"errors"
	"sync/atomic"
)

// ErrNoBackends — все бэкенды недоступны.
var ErrNoBackends = errors.New("balancer: нет живых бэкендов")

// Backend — адрес и состояние одного сервера.
type Backend struct {
	Addr  string
	alive atomic.Bool
}

// Alive сообщает, считается ли бэкенд живым.
func (b *Backend) Alive() bool { return b.alive.Load() }

// SetAlive меняет состояние; вызывается health-check'ом или при ошибке запроса.
func (b *Backend) SetAlive(v bool) { b.alive.Store(v) }

// RoundRobin раздаёт запросы по кругу.
type RoundRobin struct {
	backends []*Backend
	next     atomic.Uint64
}

// New создаёт балансировщик; все бэкенды изначально живые.
func New(addrs ...string) *RoundRobin {
	rr := &RoundRobin{}
	for _, a := range addrs {
		b := &Backend{Addr: a}
		b.SetAlive(true)
		rr.backends = append(rr.backends, b)
	}
	return rr
}

// Backends возвращает все бэкенды (для health-check'ов).
func (rr *RoundRobin) Backends() []*Backend { return rr.backends }

// Next возвращает следующий живой бэкенд за O(n) в худшем случае.
func (rr *RoundRobin) Next() (*Backend, error) {
	n := uint64(len(rr.backends))
	if n == 0 {
		return nil, ErrNoBackends
	}
	start := rr.next.Add(1) - 1 // атомарно «забронировали» позицию
	for i := range n {
		b := rr.backends[(start+i)%n]
		if b.Alive() {
			return b, nil
		}
	}
	return nil, ErrNoBackends
}
