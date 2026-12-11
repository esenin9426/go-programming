// Package lrucache — LeetCode 146. LRU Cache.
package lrucache

import "container/list"

type entry struct{ key, val int }

// LRUCache: map даёт доступ за O(1), двусвязный список из container/list
// хранит порядок использования (впереди — самые свежие).
type LRUCache struct {
	cap   int
	ll    *list.List
	items map[int]*list.Element
}

func Constructor(capacity int) LRUCache {
	return LRUCache{cap: capacity, ll: list.New(), items: make(map[int]*list.Element)}
}

func (c *LRUCache) Get(key int) int {
	el, ok := c.items[key]
	if !ok {
		return -1
	}
	c.ll.MoveToFront(el)
	return el.Value.(*entry).val
}

func (c *LRUCache) Put(key, value int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).val = value
		c.ll.MoveToFront(el)
		return
	}
	c.items[key] = c.ll.PushFront(&entry{key, value})
	if c.ll.Len() > c.cap {
		oldest := c.ll.Back()
		c.ll.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}
