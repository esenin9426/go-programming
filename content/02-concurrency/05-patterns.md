---
title: Паттерны конкурентности
description: Worker pool, pipeline, fan-out/fan-in, семафор, ограничение скорости, отмена и таймауты в реальных задачах.
---

## Worker pool

Фиксированное число воркеров читает задачи из одного канала. Это ограничивает нагрузку и количество горутин.

```go
func pool(ctx context.Context, workers int, jobs <-chan Job) <-chan Result {
	results := make(chan Result)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for j := range jobs {
				r := process(j)
				select {
				case results <- r:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results) // закрываем, когда все воркеры закончили
	}()
	return results
}
```

Обобщённая версия с сохранением порядка и остановкой по первой ошибке — [задача Worker pool](/concurrency/practice/#worker-pool).

## Pipeline (конвейер)

Каждая стадия — горутина, читающая из входного канала и пишущая в выходной. Стадии работают параллельно, как цеха на заводе.

```go
func generate(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

ctx, cancel := context.WithCancel(context.Background())
defer cancel()
for v := range square(ctx, square(ctx, generate(ctx, 1, 2, 3))) {
	fmt.Println(v) // 1 16 81
}
```

Ключевое: каждая отправка в `select` с `ctx.Done()`, иначе при раннем выходе потребителя горутины стадий зависнут навсегда (утечка).

В AI-проекте конвейер выглядит так: *чтение документов → нарезка на чанки → эмбеддинги (fan-out, с ограничением скорости API) → запись в векторную БД (батчами)*.

## Fan-out / fan-in

**Fan-out** — несколько горутин читают из одного канала (распределение работы). **Fan-in** — слияние нескольких каналов в один:

```go
func fanIn[T any](ctx context.Context, chans ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Go(func() {
			for v := range c {
				select {
				case out <- v:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() { wg.Wait(); close(out) }()
	return out
}
```

## Семафор

Ограничить одновременность без пула — буферизованный канал как счётчик:

```go
sem := make(chan struct{}, 10)
for _, u := range urls {
	sem <- struct{}{}       // занять слот (блокируется, если 10 заняты)
	wg.Go(func() {
		defer func() { <-sem }() // освободить
		fetch(u)
	})
}
wg.Wait()
```

Применяется в решении [Web Crawler Multithreaded](/concurrency/practice/#web-crawler-multithreaded).

## Ограничение скорости (rate limiting)

Внешние API (и LLM-провайдеры особенно) ограничивают число запросов в минуту. Классический алгоритм — **token bucket**: ведро на `burst` токенов пополняется со скоростью `rate`, каждый запрос забирает токен. Вы реализуете его в [задаче Rate limiter](/concurrency/practice/#rate-limiter); в продакшене используйте `golang.org/x/time/rate`:

```go
lim := rate.NewLimiter(rate.Limit(5), 10) // 5 rps, всплеск до 10
for _, req := range reqs {
	if err := lim.Wait(ctx); err != nil {
		return err
	}
	call(req)
}
```

## Первый ответ побеждает (hedged requests)

Отправить запрос в несколько реплик и взять самый быстрый ответ:

```go
func first(ctx context.Context, replicas []string, q string) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // отменит «проигравших»
	res := make(chan string, len(replicas)) // буфер: проигравшие не зависнут на отправке
	for _, r := range replicas {
		go func() {
			if v, err := query(ctx, r, q); err == nil {
				res <- v
			}
		}()
	}
	select {
	case v := <-res:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
```

## Сводка

| Задача | Инструмент |
|---|---|
| дождаться N горутин | `sync.WaitGroup` |
| N задач, первая ошибка отменяет все | `errgroup.WithContext` |
| ограничить параллельность | пул воркеров, семафор, `errgroup.SetLimit` |
| ограничить частоту | `x/time/rate` |
| поток данных по стадиям | pipeline на каналах |
| отмена и таймауты | `context` |
| общий кэш/счётчик | `Mutex`/`RWMutex`/`atomic` |

## Упражнение

@exercise concurrency/parallelmap

## Проверьте себя

```quiz
? Что даёт `errgroup.Group` по сравнению с `sync.WaitGroup`?
+ возвращает первую ошибку
+ `WithContext` отменяет остальные задачи при ошибке
+ `SetLimit` ограничивает число одновременных задач
- автоматически повторяет упавшие задачи

? Как ограничить число одновременных обращений к внешнему API без сторонних библиотек?
- `runtime.GOMAXPROCS(n)`
+ буферизованный канал на `n` мест как семафор
- `sync.Once`
- `time.Sleep` между вызовами
> Занять место: `sem <- struct{}{}`, освободить: `<-sem`.

? Что такое утечка горутины?
- горутина, которая паникует
+ горутина, которая навсегда заблокирована и не завершится, например ждёт отправки в канал, который никто не читает
- горутина, выделяющая много памяти
- горутина, запущенная из `init`
> Каждая горутина должна иметь понятный способ завершиться, чаще всего через `ctx.Done()`.
```
