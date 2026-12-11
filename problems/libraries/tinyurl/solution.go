// Package tinyurl — LeetCode 535. Encode and Decode TinyURL.
package tinyurl

import (
	"strings"
	"sync"
)

const prefix = "http://tinyurl.com/"

// Codec выдаёт короткие коды из счётчика в base62. Мьютекс делает его
// безопасным для конкурентного использования (пригодится в HTTP-сервисе).
type Codec struct {
	mu    sync.RWMutex
	next  uint64
	byID  map[string]string
	byURL map[string]string
}

func Constructor() Codec {
	return Codec{byID: map[string]string{}, byURL: map[string]string{}}
}

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func base62(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append(b, alphabet[n%62])
		n /= 62
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func (c *Codec) encode(longUrl string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if id, ok := c.byURL[longUrl]; ok {
		return id
	}
	c.next++
	id := base62(c.next)
	c.byID[id] = longUrl
	c.byURL[longUrl] = id
	return id
}

// Encode — сигнатура как на LeetCode.
func (c *Codec) Encode(longUrl string) string { return prefix + c.encode(longUrl) }

// Decode — сигнатура как на LeetCode.
func (c *Codec) Decode(shortUrl string) string {
	u, _ := c.Lookup(strings.TrimPrefix(shortUrl, prefix))
	return u
}

// Shorten возвращает только код (для HTTP-сервиса).
func (c *Codec) Shorten(longUrl string) string { return c.encode(longUrl) }

// Lookup ищет исходный URL по коду.
func (c *Codec) Lookup(id string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	u, ok := c.byID[id]
	return u, ok
}
