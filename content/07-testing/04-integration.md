---
title: Интеграционные тесты
description: Интеграционные тесты в Go — пирамида тестов, разделение через -short и теги сборки, настоящий PostgreSQL через testcontainers-go, изоляция данных транзакциями и схемами, сквозные HTTP-тесты, golden-файлы с флагом -update, тесты CLI, покрытие собранного бинарника через go build -cover и GOCOVERDIR.
---

## Пирамида и где проходит граница

| Уровень | Что проверяет | Скорость | В курсе |
|---|---|---|---|
| **Юнит** | функция или тип, зависимости — фейки | миллисекунды | почти все задачи практикумов |
| **Интеграционный** | ваш код + настоящая база, очередь, файловая система | секунды | `problems/databases/repo` |
| **Сквозной (e2e)** | весь сервис через HTTP или CLI | секунды–минуты | `examples/patterns/notes/internal/httpapi` |

Юнит-тесты быстрые, но проверяют код в изоляции. Ошибку в SQL-запросе, миграции или в том, как драйвер возвращает `NULL`, найдёт только тест с настоящей базой. Правило: **логику — юнит-тестами, границы с внешним миром — интеграционными**.

## Как отделить медленные тесты

Два стандартных способа, их часто сочетают.

**Флаг `-short`** — тест сам решает, пропуститься ли:

```go
func TestRepo(t *testing.T) {
	if testing.Short() {
		t.Skip("интеграционный тест")
	}
	...
}
```

**Тег сборки** — файл вообще не компилируется без тега:

```go
//go:build integration

package repo_test
```

```bash
go test -short ./...                 # быстро, при разработке
go test -tags integration ./...      # всё, в CI
```

Ещё один вариант, который использует курс: тест пропускается, если не задана переменная окружения с адресом базы (`PG_DSN`). В CI её выставляет [сервис-контейнер Postgres](/github/actions/#сервисы-настоящая-база-в-тестах).

## Настоящий PostgreSQL: testcontainers-go

[testcontainers-go](https://golang.testcontainers.org) поднимает Docker-контейнер прямо из теста и удаляет его после:

```go
import (
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func newTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	ctr, err := postgres.Run(ctx, "postgres:17",
		postgres.WithDatabase("app"),
		postgres.WithUsername("app"),
		postgres.WithPassword("app"),
		postgres.BasicWaitStrategies(), // дождаться готовности базы
	)
	testcontainers.CleanupContainer(t, ctr) // удалить контейнер после теста
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}
```

- Тест работает одинаково на ноутбуке и в CI: нужен только Docker.
- Контейнер стартует несколько секунд. Поднимайте его **один раз на пакет** в `TestMain` или через `sync.OnceValue`, а изоляцию тестов делайте внутри базы.
- `ctr.Snapshot` и `ctr.Restore` сохраняют и восстанавливают состояние базы — быстрее, чем пересоздавать контейнер.
- Есть модули для ClickHouse, Redis, Kafka, NATS, MinIO и других.

Альтернатива без Docker в тесте — сервис-контейнер CI плюс `PG_DSN`, как в этом курсе. Проще, но локально базу нужно поднять самому (`docker compose up -d postgres`).

## Изоляция данных

Тесты с одной базой мешают друг другу: один удалил строку, которую читает другой. Варианты от быстрого к надёжному:

1. **Транзакция с откатом.** Каждый тест работает в транзакции, которая откатывается в `Cleanup`. Очень быстро, но не подходит, если код сам управляет транзакциями.

   ```go
   tx, _ := pool.Begin(ctx)
   t.Cleanup(func() { tx.Rollback(context.Background()) })
   repo := NewRepo(tx) // репозиторий принимает интерфейс, который реализуют и pool, и tx
   ```

2. **Своя схема на тест.** `CREATE SCHEMA test_<имя>`, миграции в ней, `search_path` в строке подключения, `DROP SCHEMA ... CASCADE` в `Cleanup`. Тесты можно запускать параллельно.
3. **Своя база из шаблона.** Миграции один раз применяются к базе-шаблону, а каждый тест делает `CREATE DATABASE t_123 TEMPLATE app_template` — копия за десятки миллисекунд.
4. **`TRUNCATE` перед тестом** — просто, но тесты пакета нельзя запускать параллельно.

Уникальные данные (`email: fmt.Sprintf("u%d@test", rand.Int())`) — дополнительная страховка от пересечений.

## Сквозные HTTP-тесты

Весь сервис собирается в `http.Handler` и тестируется через `httptest`: маршрутизация, middleware, JSON, коды ответа. Так устроены тесты сервиса заметок из [модуля 8](/patterns/clean-architecture/):

```go
h := httpapi.New(note.NewService(memory.New(), time.Now), slog.New(slog.DiscardHandler))
srv := httptest.NewServer(h)
defer srv.Close()
req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/notes", strings.NewReader(`{"title":"x"}`))
req.Header.Set("X-User", "ann") // сервис заметок определяет пользователя по заголовку
resp, err := srv.Client().Do(req)
```

Если обработчики принимают зависимости через конструктор, в сквозном тесте можно собрать сервис с настоящей базой из testcontainers и фейковым внешним API.

## Golden-файлы

Когда результат — большой текст (отчёт, сгенерированный код, HTML, ответ API), сравнивать его строкой в тесте неудобно. **Golden-файл** хранит эталон в `testdata/`, а флаг `-update` перезаписывает его:

@include problems/testing/report/solution_test.go

```bash
go test ./problems/testing/report -update   # обновить эталоны
git diff problems/testing/report/testdata   # посмотреть, что изменилось
```

Главная ценность — **изменения вывода проходят ревью**: в pull request видно, как поменялся отчёт. Не обновляйте эталоны вслепую: сначала посмотрите diff.

## Тесты CLI

Утилиту командной строки можно тестировать двумя способами:

- **Вынести логику в `run(args []string, stdin io.Reader, stdout, stderr io.Writer) int`**, а `main` оставить в одну строку: `os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))`. Тест вызывает `run` с буферами — быстро и без процессов.
- **Собрать бинарник и запускать его** через `os/exec` в `TestMain`. Для сценариев «команда → вывод → файлы» есть [`testscript`](https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript) — на нём написаны тесты самой команды `go`.

## Покрытие собранного бинарника

С Go 1.20 покрытие можно собрать не только с юнит-тестов, но и с **запущенной программы** — например, во время сквозных тестов:

```bash
go build -cover -o app.bin ./cmd/app
mkdir -p cov
GOCOVERDIR=cov ./app.bin          # каждый запуск дописывает данные в cov/
GOCOVERDIR=cov ./app.bin --flag
go tool covdata percent -i=cov    # покрытие по пакетам
go tool covdata textfmt -i=cov -o cover.out  # формат обычного coverprofile
```

Мы проверили: два запуска программы с разными аргументами дали 100 % покрытия маленького `main`, а `cover.out` открывается обычным `go tool cover -html`. Порог покрытия для CI — в [модуле 12](/github/quality/#порог-покрытия).

## Проверьте себя

```quiz
? Как сделать, чтобы файл с интеграционными тестами не компилировался при обычном `go test`?
+ строка `//go:build integration` в начале файла и запуск с `-tags integration`
- назвать файл `integration.go`
- положить его в `testdata/`
- вызвать `t.Skip()` в `init()`

? Почему контейнер testcontainers лучше поднимать один раз на пакет, а не на каждый тест?
+ старт контейнера занимает секунды; изоляцию тестов дешевле делать внутри базы
- Docker не позволяет запускать несколько контейнеров
- testcontainers не поддерживает `t.Cleanup`
- так требует PostgreSQL

? Какой способ изоляции данных позволяет параллельные тесты и работает с кодом, который сам открывает транзакции?
- `TRUNCATE` перед каждым тестом
- одна транзакция с откатом на тест
+ отдельная схема или база из шаблона на каждый тест
- общая база без изоляции

? Зачем флаг `-update` в тестах с golden-файлами?
+ перезаписать эталон в `testdata/` новым выводом, а изменения затем проверить в `git diff`
- обновить зависимости
- пропустить сравнение
- обновить версию Go

? Как получить покрытие кода при запуске собранной программы, а не тестов?
+ `go build -cover`, запуск с `GOCOVERDIR`, затем `go tool covdata`
- `go run -cover`
- это невозможно
- `go test -coverprofile` с флагом `-binary`
```
