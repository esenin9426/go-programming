---
title: Тестирование сервисов
description: httptest, интерфейсы и фейки вместо моков, testify, golden-файлы, интеграционные тесты с testcontainers.
---

Урок о библиотеках для тестов сервисов. Как устроено тестирование в Go целиком — в [модуле 7](/testing/).

## httptest

Два режима: вызвать обработчик напрямую или поднять настоящий сервер на случайном порту.

```go
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/livez", nil)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestClient(t *testing.T) {
	// Фейковый внешний API для тестирования HTTP-клиента
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"gopher"}`))
	}))
	defer srv.Close()

	got, err := getJSON[Profile](t.Context(), srv.URL)
	// ...
}
```

Оба подхода используются в тестах [REST-сервиса из практикума](/libraries/practice/#rest-сервис-сокращения-ссылок).

## Фейки через интерфейсы

Самый идиоматичный способ изолировать зависимость — небольшой интерфейс у потребителя и простая реализация в тесте:

```go
// в пакете сервиса
type LLM interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// в тесте
type fakeLLM struct{ reply string; err error; calls int }

func (f *fakeLLM) Complete(context.Context, string) (string, error) {
	f.calls++
	return f.reply, f.err
}
```

Так тестируются и AI-компоненты: мы проверяем **нашу** логику (повторы, разбор tool calls, кэш), не платя за вызовы модели. Пример — `Sink` в [батчере событий](/databases/practice/#пакетная-запись-событий-в-clickhouse).

Генераторы моков (`mockery`, `go.uber.org/mock`) полезны для больших интерфейсов, но для 1–3 методов фейк руками проще и читабельнее.

## testify

[`stretchr/testify`](https://github.com/stretchr/testify) сокращает проверки:

```go
import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	id, err := repo.Create(ctx, note)
	require.NoError(t, err)            // require — останавливает тест
	got, err := repo.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, note.Title, got.Title) // assert — продолжает
	assert.ElementsMatch(t, []string{"go"}, got.Tags)
}
```

Многие команды обходятся стандартным `testing` + `cmp.Diff` из `github.com/google/go-cmp` для наглядных диффов.

## Golden-файлы

Для больших выводов (сгенерированный HTML, промпты для LLM) ожидаемый результат хранят в `testdata/*.golden` и обновляют флагом:

```go
var update = flag.Bool("update", false, "обновить golden-файлы")

func TestPrompt(t *testing.T) {
	got := BuildPrompt(input)
	golden := filepath.Join("testdata", t.Name()+".golden")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(want) {
		t.Errorf("prompt differs:\n%s", cmp.Diff(string(want), got))
	}
}
```

## Интеграционные тесты

С реальной базой данных — два варианта:

1. **Переменная окружения + docker compose** (как в [репозитории заметок](/databases/practice/#репозиторий-заметок-на-pgx)): тест пропускается через `t.Skip`, если `PG_DSN` не задан.
2. **[testcontainers-go](https://golang.testcontainers.org/)** — тест сам поднимает контейнер:

```go
ctr, err := postgres.Run(ctx, "postgres:17",
	postgres.WithDatabase("app"), postgres.WithUsername("app"), postgres.WithPassword("app"),
	postgres.BasicWaitStrategies())
require.NoError(t, err)
t.Cleanup(func() { ctr.Terminate(context.Background()) })
dsn, _ := ctr.ConnectionString(ctx, "sslmode=disable")
```

Разделяйте быстрые юнит-тесты и медленные интеграционные: build-тег `//go:build integration` или `testing.Short()`.

## Проверьте себя

```quiz
? Как протестировать HTTP-обработчик без запуска сервера?
- нельзя, нужен настоящий сервер
+ `httptest.NewRecorder()` и `httptest.NewRequest`, затем `h.ServeHTTP(w, r)`
- через `curl`
- через `net.Listen`
> Для клиента, которому нужен сервер, есть `httptest.NewServer`.

? Что такое golden-файл?
- файл с паролями для тестов
+ файл с ожидаемым выводом в `testdata/`, с которым сравнивается результат; обновляется флагом
- лог успешного запуска тестов
- бинарник для интеграционных тестов

? Как подменить базу данных в юнит-тесте сервиса без библиотек моков?
+ сервис зависит от интерфейса, а в тесте передаётся простой фейк, реализующий его
- изменить глобальную переменную драйвера
- закомментировать вызовы базы
- это невозможно без gomock
```
