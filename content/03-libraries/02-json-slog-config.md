---
title: JSON, логи и конфигурация
description: encoding/json — теги, потоковое декодирование, кастомные типы; log/slog; конфигурация из окружения.
---

## encoding/json

```go
type Message struct {
	ID       int64             `json:"id"`
	Role     string            `json:"role"`
	Content  string            `json:"content"`
	Meta     map[string]string `json:"meta,omitempty"`  // пропустить, если пусто
	Internal string            `json:"-"`               // никогда не сериализовать
	Tokens   *int              `json:"tokens,omitzero"` // Go 1.24+: пропустить нулевое значение
}

b, err := json.Marshal(msg)               // → []byte
err = json.Unmarshal(b, &msg)             // ← []byte
b, _ = json.MarshalIndent(msg, "", "  ")
```

- Сериализуются только **экспортируемые** поля.
- Числа в `any` декодируются как `float64`. Нужна точность — `dec.UseNumber()` или конкретный тип.
- Неизвестные поля молча игнорируются; для строгого API — `dec.DisallowUnknownFields()`.

### Потоки

Для HTTP и файлов используйте `Encoder`/`Decoder` — без промежуточного `[]byte`:

```go
dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)) // лимит 1 МБ
if err := dec.Decode(&req); err != nil { /* 400 */ }
json.NewEncoder(w).Encode(resp)
```

JSON Lines (одна запись на строку — формат датасетов для ML):

```go
dec := json.NewDecoder(file)
for {
	var rec Record
	if err := dec.Decode(&rec); err == io.EOF {
		break
	} else if err != nil {
		return err
	}
	process(rec)
}
```

### Отложенное и кастомное декодирование

```go
type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"` // декодируем позже, когда знаем Type
}

switch ev.Type {
case "tool_call":
	var tc ToolCall
	json.Unmarshal(ev.Data, &tc)
}
```

Тип может сам управлять своим представлением, реализовав `MarshalJSON`/`UnmarshalJSON` (или `MarshalText` для ключей map и строк).

> Скоро в стандартной библиотеке появится `encoding/json/v2` (сейчас — эксперимент `GOEXPERIMENT=jsonv2`): быстрее и строже. API v1 продолжит работать.

## log/slog — структурные логи

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
slog.SetDefault(logger)

slog.Info("request", "method", "GET", "path", "/api", "status", 200, "dur", 15*time.Millisecond)
// {"time":"...","level":"INFO","msg":"request","method":"GET","path":"/api","status":200,"dur":15000000}

reqLog := logger.With("request_id", id) // общий набор полей
reqLog.Error("db failed", "err", err)

logger.LogAttrs(ctx, slog.LevelDebug, "fast path", slog.Int("n", n)) // без аллокаций
```

JSON-логи разбирают Loki, Elasticsearch, ClickHouse (модуль 5!) и облачные системы логирования. Для локальной разработки — `slog.NewTextHandler`.

## Конфигурация

[Twelve-Factor App](https://12factor.net/ru/config): конфигурация — в переменных окружения. Это естественно для Docker и Kubernetes.

```go
type Config struct {
	Addr        string
	DatabaseURL string
	LLMModel    string
	Timeout     time.Duration
}

func Load() (Config, error) {
	c := Config{
		Addr:     env("ADDR", ":8080"),
		LLMModel: env("LLM_MODEL", "qwen3.5:2b"),
	}
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	var err error
	if c.Timeout, err = time.ParseDuration(env("TIMEOUT", "30s")); err != nil {
		return c, fmt.Errorf("TIMEOUT: %w", err)
	}
	return c, nil
}

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok {
		return v
	}
	return def
}
```

Когда полей много, берут [`caarlos0/env`](https://github.com/caarlos0/env) — то же самое на тегах:

```go
type Config struct {
	Addr        string        `env:"ADDR" envDefault:":8080"`
	DatabaseURL string        `env:"DATABASE_URL,required"`
	Timeout     time.Duration `env:"TIMEOUT" envDefault:"30s"`
}
cfg, err := env.ParseAs[Config]()
```

Секреты (API-ключи) — только из окружения или секрет-хранилища, никогда в коде и в git.

## Упражнение

@exercise libraries/jsonapi

## Проверьте себя

```quiz
? Что выведет `json.Marshal(P{Name: "a", age: 3})`?
~~~go
type P struct {
	Name string `json:"name"`
	age  int
	Tag  string `json:"tag,omitempty"`
}
~~~
+ `{"name":"a"}`
- `{"name":"a","age":3}`
- `{"name":"a","age":3,"tag":""}`
- `{"Name":"a"}`
> Неэкспортированные поля пропускаются, а `omitempty` убирает пустую строку.

? Чем `log/slog` лучше `log.Printf` для сервисов?
+ структурированные пары ключ–значение
+ вывод в JSON для систем сбора логов
+ уровни логирования
- он пишет быстрее любого логгера
> Логи в JSON удобно фильтровать по полям в Loki, Elasticsearch и других системах.

? Как вернуть клиенту ошибку, если тело запроса содержит неизвестные поля?
- это невозможно с `encoding/json`
+ `dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()`
- `json.Unmarshal` по умолчанию возвращает ошибку
- проверить через `reflect`
```
