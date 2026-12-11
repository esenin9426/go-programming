// Package ttlcache — обобщённый кэш с временем жизни записей.
//
// Паттерны в одном файле:
//   - дженерики: Cache[K comparable, V any] для любых ключей и значений;
//   - функциональные опции: New(WithTTL(...), WithClock(...));
//   - внедрение зависимости «часы»: в тестах время двигается вручную,
//     без time.Sleep;
//   - singleflight-подобная загрузка GetOrLoad: при промахе одновременные
//     запросы одного ключа вызывают загрузчик один раз.
package ttlcache

import (
	"sync"
	"time"
)

// Clock — зависимость от времени. Интерфейс объявлен там, где используется.
type Clock interface{ Now() time.Time }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

type entry[V any] struct {
	val     V
	expires time.Time
}

type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	items    map[K]entry[V]
	inflight map[K]*call[V]
	ttl      time.Duration
	clock    Clock
	max      int
}

// Option настраивает кэш. Опции применяются по порядку в New.
type Option func(*config)

type config struct {
	ttl   time.Duration
	clock Clock
	max   int
}

func WithTTL(d time.Duration) Option { return func(c *config) { c.ttl = d } }
func WithClock(cl Clock) Option      { return func(c *config) { c.clock = cl } }

// WithMaxEntries ограничивает размер: при переполнении удаляются истёкшие
// записи, а если таких нет — новая запись не добавляется.
func WithMaxEntries(n int) Option { return func(c *config) { c.max = n } }

func New[K comparable, V any](opts ...Option) *Cache[K, V] {
	cfg := config{ttl: time.Minute, clock: realClock{}} // разумные значения по умолчанию
	for _, o := range opts {
		o(&cfg)
	}
	return &Cache[K, V]{
		items: map[K]entry[V]{}, inflight: map[K]*call[V]{},
		ttl: cfg.ttl, clock: cfg.clock, max: cfg.max,
	}
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(k)
}

func (c *Cache[K, V]) getLocked(k K) (V, bool) {
	e, ok := c.items[k]
	if !ok || !c.clock.Now().Before(e.expires) {
		var zero V
		return zero, false
	}
	return e.val, true
}

func (c *Cache[K, V]) Set(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setLocked(k, v)
}

func (c *Cache[K, V]) setLocked(k K, v V) {
	if _, exists := c.items[k]; !exists && c.max > 0 && len(c.items) >= c.max {
		now := c.clock.Now()
		for key, e := range c.items {
			if !now.Before(e.expires) {
				delete(c.items, key)
			}
		}
		if len(c.items) >= c.max {
			return
		}
	}
	c.items[k] = entry[V]{v, c.clock.Now().Add(c.ttl)}
}

func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// GetOrLoad возвращает значение из кэша или загружает его. Пока загрузка
// идёт, остальные вызовы с тем же ключом ждут её результата, а не
// запускают свою (защита от «эффекта толпы» на холодном кэше).
func (c *Cache[K, V]) GetOrLoad(k K, load func(K) (V, error)) (V, error) {
	c.mu.Lock()
	if v, ok := c.getLocked(k); ok {
		c.mu.Unlock()
		return v, nil
	}
	if cl, ok := c.inflight[k]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.val, cl.err
	}
	cl := &call[V]{done: make(chan struct{})}
	c.inflight[k] = cl
	c.mu.Unlock()

	cl.val, cl.err = load(k) // загрузка без блокировки: другие ключи не ждут

	c.mu.Lock()
	delete(c.inflight, k)
	if cl.err == nil {
		c.setLocked(k, cl.val)
	}
	c.mu.Unlock()
	close(cl.done)
	return cl.val, cl.err
}
