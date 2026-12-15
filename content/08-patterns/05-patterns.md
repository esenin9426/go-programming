---
title: Паттерны в Go
description: Классические паттерны проектирования в идиоматичном Go — стратегия и функции, декоратор и middleware, адаптер, наблюдатель на каналах, синглтон через sync.OnceValue, фабрика, строитель, машина состояний — и паттерны, которые в Go не нужны.
---

Книга «Банды четырёх» написана для C++ и Smalltalk. Многие её паттерны обходят ограничения этих языков. В Go есть функции первого класса, неявные интерфейсы, встраивание и каналы, поэтому часть паттернов превращается в одну строку, а часть не нужна вовсе.

## Стратегия — это функция или маленький интерфейс

```go
// Java: interface DiscountStrategy + 3 класса. Go:
type Discount func(total int) int

func Percent(p int) Discount { return func(t int) int { return t * (100 - p) / 100 } }
func Fixed(x int) Discount   { return func(t int) int { return max(t-x, 0) } }

func Checkout(total int, d Discount) int { return d(total) }
```

Если поведение состоит из одного метода, функциональный тип проще интерфейса. Если методов несколько или нужно состояние — маленький интерфейс. Стандартная библиотека полна стратегий-функций: `sort.Slice(xs, less)`, `slices.SortFunc`, `strings.Map`, `http.HandlerFunc`.

## Адаптер: функция, которая реализует интерфейс

Самый известный адаптер в Go — `http.HandlerFunc`:

```go
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) { f(w, r) }
```

Методы можно объявлять у любого именованного типа, в том числе у функции. Поэтому обычная функция подходит туда, где ждут интерфейс `http.Handler`. Тот же приём пригодится для ваших интерфейсов из одного метода.

## Декоратор и middleware

Декоратор оборачивает объект, сохраняя интерфейс, и добавляет поведение. В Go это обычно функция `func(Handler) Handler`:

```go
type Middleware func(http.Handler) http.Handler

func Logging(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			log.Info("запрос", "path", r.URL.Path, "dur", time.Since(start))
		})
	}
}

// Chain применяет middleware так, что первый в списке — самый внешний.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range slices.Backward(mws) {
		h = mw(h)
	}
	return h
}
```

Тот же паттерн работает не только для HTTP. Можно обернуть интерфейс репозитория: `cachedRepo` с кэшем поверх `postgresRepo`, или `instrumentedRepo` с метриками. Сервис этого не заметит. Пакет `io` устроен так же: `bufio.NewReader(gzip.NewReader(file))`.

## Наблюдатель: каналы или колбэки

В Go подписку на события делают двумя способами:

- **колбэки** `OnChange(func(Event))` — просто, но обработчик выполняется в горутине того, кто публикует, и медленный подписчик тормозит всех;
- **каналы** — у каждого подписчика свой буферизованный канал, публикация не блокируется. Реализация с отпиской через `context` и подсчётом потерянных событий — в [практикуме](/patterns/practice/#шина-событий).

## Синглтон: sync.OnceValue

Если объект действительно должен быть один на процесс (тяжёлая таблица, клиент к внешнему сервису в маленькой утилите), его создают лениво и потокобезопасно:

```go
var loadCountries = sync.OnceValues(func() (map[string]string, error) {
	return parseCountries(countriesCSV) // выполнится один раз, даже при одновременных вызовах
})

func CountryName(code string) (string, error) {
	m, err := loadCountries()
	if err != nil {
		return "", err
	}
	return m[code], nil
}
```

`sync.OnceFunc`, `sync.OnceValue` и `sync.OnceValues` (Go 1.21) заменили ручной `sync.Once` с глобальной переменной. Помните, что синглтон — это глобальное состояние: для зависимостей сервиса лучше [явная передача](/patterns/di/).

## Фабрика: функция New

Фабричный метод в Go — функция `New...`, которая возвращает готовый к работе объект или ошибку. Фабрика с выбором реализации — `switch` по конфигурации в корне композиции:

```go
func newStorage(ctx context.Context, cfg Config) (note.Repository, error) {
	switch cfg.Storage {
	case "postgres":
		return postgres.New(ctx, cfg.DatabaseURL)
	case "memory":
		return memory.New(), nil
	}
	return nil, fmt.Errorf("неизвестное хранилище %q", cfg.Storage)
}
```

Это одно из немногих мест, где возвращать интерфейс оправдано: вызывающий код не должен знать, какая реализация выбрана.

## Строитель

Классический строитель с цепочкой `.SetX().SetY().Build()` в Go встречается редко: его заменяют функциональные опции или структура конфигурации. Цепочки уместны для **построения запросов**, где порядок и повторы имеют смысл (`squirrel`, построители SQL) и в тестовых фабриках данных:

```go
u := NewUserBuilder().WithName("Аня").Admin().Build() // в тестах
```

## Машина состояний

Состояния заказа, соединения или парсера удобно описывать таблицей переходов. Так видно все разрешённые переходы сразу, и нельзя случайно перескочить:

```go
type State int

const (
	Created State = iota
	Paid
	Shipped
	Cancelled
)

var transitions = map[State][]State{
	Created: {Paid, Cancelled},
	Paid:    {Shipped, Cancelled},
}

func (o *Order) MoveTo(next State) error {
	if !slices.Contains(transitions[o.State], next) {
		return fmt.Errorf("переход %v → %v запрещён", o.State, next)
	}
	o.State = next
	return nil
}
```

Для лексеров и протоколов есть приём Роба Пайка: **состояние — это функция**, которая возвращает следующее состояние, `type stateFn func(*lexer) stateFn`. Так устроен лексер пакета `text/template`.

## Паттерны, которые в Go не нужны

| Паттерн | Почему не нужен |
|---|---|
| Итератор | встроен: `for range` и `iter.Seq` |
| Шаблонный метод | нет наследования; передайте функцию-шаг или используйте встраивание |
| Прототип | значения копируются присваиванием; глубокая копия — явный метод `Clone` |
| Посетитель | `switch v := x.(type)` по типам (так обходят AST в `go/ast`) |
| Пул объектов | есть `sync.Pool` |
| Producer-consumer, очередь задач | каналы и горутины ([модуль 2](/concurrency/patterns/)) |

## Упражнение

@exercise patterns/middleware

## Проверьте себя

```quiz
? Почему обычная функция подходит туда, где ожидается `http.Handler`?
- компилятор автоматически превращает функции в интерфейсы
+ её можно привести к типу `http.HandlerFunc`, у которого есть метод `ServeHTTP`
- `http.Handler` — это псевдоним для `func(ResponseWriter, *Request)`
- через рефлексию в пакете `net/http`
> Методы можно объявлять у любого именованного типа, в том числе у функционального.

? `Chain(h, A, B, C)` должна сделать `A` самым внешним middleware. В каком порядке оборачивать?
- `A(B(C))` — сначала применить `A`, потом `B`, потом `C`
+ перебрать список с конца: `h = C(h)`, потом `B`, потом `A`
- порядок не важен
- через горутины, чтобы они выполнялись одновременно
> Последняя обёртка становится внешней, поэтому идём от конца списка.

? Что даёт `sync.OnceValues(f)` по сравнению с вызовом `f()` при старте программы?
+ ленивую инициализацию при первом обращении
+ гарантию, что `f` выполнится один раз даже при одновременных вызовах
- автоматический повтор, если `f` вернула ошибку
- освобождение памяти после использования
> Результат и ошибка запоминаются. Повторного вызова после ошибки не будет.

? Какой паттерн в Go обычно заменяют конструкцией `switch v := x.(type)`?
- стратегию
- декоратор
+ посетителя
- наблюдателя
```
