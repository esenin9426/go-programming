// Package hitcounter — LeetCode 362. Design Hit Counter и его версия
// для реального сервиса.
//
// В версии LeetCode время приходит параметром: Hit(timestamp) и
// GetHits(timestamp) — сколько обращений за последние 300 секунд. Такой код
// легко тестировать: время — просто число.
//
// В сервисе время берут из time.Now(), и раньше такой код тестировали
// через внедрённые «часы». С Go 1.25 есть testing/synctest: внутри
// synctest.Test время фальшивое, и тест «ждёт» 5 минут мгновенно, не меняя
// код. Window — версия для сервиса, безопасная для многих горутин.
package hitcounter

import (
	"sync"
	"time"
)

// HitCounter — решение LeetCode 362: кольцевой буфер на 300 секунд,
// O(1) памяти и O(300) на запрос, независимо от числа обращений.
type HitCounter struct {
	times [300]int
	hits  [300]int
}

func Constructor() HitCounter { return HitCounter{} }

func (c *HitCounter) Hit(timestamp int) {
	i := timestamp % 300
	if c.times[i] != timestamp {
		c.times[i], c.hits[i] = timestamp, 0 // ячейка от старой секунды — сбрасываем
	}
	c.hits[i]++
}

func (c *HitCounter) GetHits(timestamp int) int {
	total := 0
	for i := range 300 {
		if timestamp-c.times[i] < 300 {
			total += c.hits[i]
		}
	}
	return total
}

// Window считает события за последний период по настоящим часам.
type Window struct {
	mu     sync.Mutex
	period time.Duration
	events []time.Time // по возрастанию
}

func NewWindow(period time.Duration) *Window { return &Window{period: period} }

func (w *Window) Hit() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.events = append(w.events, time.Now())
	w.evict()
}

func (w *Window) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.evict()
	return len(w.events)
}

func (w *Window) evict() {
	cutoff := time.Now().Add(-w.period)
	i := 0
	for i < len(w.events) && !w.events[i].After(cutoff) {
		i++
	}
	w.events = w.events[i:]
}
