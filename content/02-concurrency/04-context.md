---
title: context
description: Отмена и дедлайны через context.Context, передача по цепочке вызовов, значения, WithCancelCause, AfterFunc.
---

`context.Context` — стандартный способ сказать цепочке функций и горутин: «хватит, результат больше не нужен». HTTP-сервер отменяет контекст запроса, когда клиент отключился; база данных прерывает запрос; LLM-клиент закрывает стрим.

## Зачем нужен context

В Java отмену делают через `Thread.interrupt()`, в C# — через `CancellationToken`, в JS — через `AbortController`. В Go роль всего этого играет `context.Context`, и это **соглашение для всей экосистемы**: каждая функция, которая ходит в сеть, в базу или может долго работать, первым параметром принимает `ctx`.

Контекст несёт три вещи:

1. **Сигнал отмены** — канал `Done()`, который закрывается, когда работу пора прекратить (клиент закрыл соединение, сработал таймаут, сервер останавливается).
2. **Дедлайн** — абсолютное время, к которому всё должно закончиться. Он передаётся вниз по цепочке: если у запроса осталось 200 мс, вызов базы получит не больше 200 мс.
3. **Значения уровня запроса** — ID запроса, данные трассировки. Не параметры бизнес-логики!

Контексты образуют **дерево**: дочерний контекст отменяется вместе с родителем, но не наоборот. Отмена — кооперативная: контекст ничего не прерывает принудительно, код сам проверяет `ctx.Done()` или `ctx.Err()`. Стандартные библиотеки (`net/http`, `database/sql`, pgx, gRPC) делают это за вас.

## Интерфейс

```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)
	Done() <-chan struct{}  // закрывается при отмене
	Err() error             // context.Canceled или context.DeadlineExceeded
	Value(key any) any
}
```

## Создание

```go
ctx := context.Background()                      // корень: main, тесты, фоновые задачи

ctx, cancel := context.WithCancel(parent)        // ручная отмена
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
ctx, cancel := context.WithDeadline(parent, t)
defer cancel() // ВСЕГДА: освобождает ресурсы, даже если таймаут уже сработал

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop() // отмена по Ctrl+C / SIGTERM — основа graceful shutdown
```

Отмена распространяется **вниз** по дереву: отменили родителя — отменены все дети. Дочерний контекст не может продлить дедлайн родителя.

## Как писать функции с context

1. `ctx` — первый параметр, называется `ctx`.
2. Не храните контекст в структурах (исключение — объекты, живущие ровно один запрос).
3. Передавайте его во все блокирующие вызовы: `http.NewRequestWithContext`, `db.QueryContext`/`pool.Query(ctx…)`, клиенты API.
4. В собственных циклах проверяйте `ctx.Done()`:

```go
func process(ctx context.Context, jobs <-chan Job) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case j, ok := <-jobs:
			if !ok {
				return nil
			}
			if err := handle(ctx, j); err != nil {
				return err
			}
		}
	}
}
```

## Таймаут на вызов внешнего сервиса

```go
func fetchProfile(ctx context.Context, id string) (*Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"/users/"+id, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err // при таймауте: context deadline exceeded
	}
	defer resp.Body.Close()
	var p Profile
	return &p, json.NewDecoder(resp.Body).Decode(&p)
}
```

## Причина отмены

```go
ctx, cancel := context.WithCancelCause(parent)
cancel(fmt.Errorf("worker 3: %w", err))
// ...
context.Cause(ctx) // та самая ошибка, а не просто context.Canceled
```

Используется в решении [Worker pool](/concurrency/practice/#worker-pool): первая ошибка воркера отменяет остальных и возвращается вызывающему.

Также полезны: `context.WithTimeoutCause`, `context.AfterFunc(ctx, f)` (вызвать `f` при отмене), `context.WithoutCancel(ctx)` (сохранить значения, но отвязаться от отмены — для фоновой работы после ответа клиенту).

## Значения в контексте

```go
type ctxKey struct{} // неэкспортируемый тип — нет коллизий с другими пакетами

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}
```

Только для данных **уровня запроса**, пересекающих границы API: request ID, трассировка, аутентифицированный пользователь. Не передавайте через контекст обязательные параметры функций — это скрытые зависимости.

## Проверьте себя

```quiz
? Что обязательно сделать после `ctx, cancel := context.WithTimeout(...)`?
+ вызвать `cancel()`, обычно через `defer cancel()`
- ничего, контекст освободится сам
- вызвать `ctx.Close()`
- дождаться `ctx.Done()`
> Иначе ресурсы таймера живут до истечения времени. `go vet` предупреждает о пропущенном `cancel`.

? Каким параметром передают context в функцию?
+ первым, с именем `ctx`
- последним
- через поле структуры
- через глобальную переменную

? Для чего НЕ стоит использовать `context.WithValue`?
- для ID запроса
- для данных трассировки
+ для необязательных параметров функции вроде лимита или флага
- для данных аутентифицированного пользователя в middleware
> Параметры передают явными аргументами — так их видно в сигнатуре.
```
