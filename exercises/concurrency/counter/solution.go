//go:build solution

package counter

import (
	"cmp"
	"slices"
	"sync"
)

type Counter struct {
	mu sync.RWMutex
	m  map[string]int
}

func New() *Counter { return &Counter{m: map[string]int{}} }

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	c.m[key]++
	c.mu.Unlock()
}

func (c *Counter) Get(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.m[key]
}

type Entry struct {
	Key   string
	Count int
}

func (c *Counter) Top(n int) []Entry {
	c.mu.RLock()
	all := make([]Entry, 0, len(c.m))
	for k, v := range c.m {
		all = append(all, Entry{k, v})
	}
	c.mu.RUnlock() // сортируем уже без блокировки
	slices.SortFunc(all, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Key, b.Key))
	})
	return all[:min(n, len(all))]
}
