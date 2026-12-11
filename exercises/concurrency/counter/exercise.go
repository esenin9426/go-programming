//go:build !solution

// Упражнение: потокобезопасный счётчик по ключам.
//
// Counter считает события по ключам (например, запросы по URL) и вызывается
// из многих горутин одновременно. Реализуйте методы:
//
//   - Inc(key) — увеличить счётчик ключа на 1;
//   - Get(key) — текущее значение;
//   - Top(n) — n ключей с наибольшими значениями по убыванию (при равенстве —
//     по алфавиту). Top не должен возвращать внутреннюю map наружу.
//
// Проверяйте с детектором гонок: go run ./cmd/check -race concurrency/counter
package counter

type Counter struct {
	// добавьте поля
}

func New() *Counter {
	panic("TODO: реализуйте")
}

func (c *Counter) Inc(key string) {
	panic("TODO: реализуйте")
}

func (c *Counter) Get(key string) int {
	panic("TODO: реализуйте")
}

type Entry struct {
	Key   string
	Count int
}

func (c *Counter) Top(n int) []Entry {
	panic("TODO: реализуйте")
}
