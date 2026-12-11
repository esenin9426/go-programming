---
title: Миграции и sqlc
description: Версионирование схемы с goose, встраивание миграций в бинарник, генерация типобезопасного кода из SQL с sqlc.
---

## Миграции: goose

Схема базы меняется вместе с кодом и должна храниться в git как пронумерованные миграции.

```sql
-- migrations/00001_notes.sql
-- +goose Up
CREATE TABLE notes (
    id         BIGSERIAL PRIMARY KEY,
    author     TEXT NOT NULL,
    title      TEXT NOT NULL,
    tags       TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE notes;
```

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir migrations postgres "$PG_DSN" up
goose -dir migrations postgres "$PG_DSN" status
```

Миграции можно **встроить в бинарник** через `embed` и применять при старте сервиса (или отдельным Job в Kubernetes перед деплоем):

```go
//go:embed migrations/*.sql
var migrations embed.FS

func migrate(dsn string) error {
	db, err := sql.Open("pgx", dsn) // драйвер из github.com/jackc/pgx/v5/stdlib
	if err != nil {
		return err
	}
	defer db.Close()
	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, "migrations")
}
```

Правила: миграции не редактируют после применения в общем окружении; изменения должны быть **обратно совместимыми** с работающей версией кода (сначала добавить колонку, задеплоить код, потом удалить старую).

## sqlc: SQL → Go

[`sqlc`](https://sqlc.dev) читает схему и запросы и генерирует типобезопасный код. Вы пишете обычный SQL, а не строите запросы в Go.

```yaml
# sqlc.yaml
version: "2"
sql:
  - engine: postgresql
    schema: migrations
    queries: queries
    gen:
      go:
        package: db
        out: internal/db
        sql_package: pgx/v5
```

```sql
-- queries/notes.sql
-- name: GetNote :one
SELECT * FROM notes WHERE id = $1;

-- name: ListNotesByAuthor :many
SELECT * FROM notes WHERE author = $1 ORDER BY id DESC LIMIT $2;

-- name: CreateNote :one
INSERT INTO notes (author, title, tags) VALUES ($1, $2, $3) RETURNING *;
```

```bash
sqlc generate
```

Результат — методы с проверенными при генерации типами:

```go
q := db.New(pool)
note, err := q.CreateNote(ctx, db.CreateNoteParams{Author: "ann", Title: "pgx", Tags: []string{"go"}})
list, err := q.ListNotesByAuthor(ctx, db.ListNotesByAuthorParams{Author: "ann", Limit: 20})
```

## Что выбрать

| Подход | Когда |
|---|---|
| pgx напрямую | немного запросов, полный контроль (как в практикуме) |
| sqlc | много запросов, хочется SQL + типобезопасность — **рекомендуемый выбор** |
| ORM (gorm, ent, bun) | CRUD-админки, быстрый прототип; сложные запросы всё равно пишут на SQL |
| построители запросов (squirrel) | действительно динамические фильтры |

## Проверьте себя

```quiz
? Что делает sqlc?
- ORM, строящий SQL во время работы
+ генерирует типобезопасный Go-код из SQL-запросов и схемы
- применяет миграции
- проверяет производительность запросов

? Как применять миграции goose при старте сервиса без отдельных файлов рядом с бинарником?
+ встроить их через `embed.FS` и вызвать goose из кода
- скопировать каталог в контейнер
- применять вручную через psql
- это невозможно

? Почему изменение уже применённой миграции — плохая идея?
+ на базах, где она уже выполнена, изменение не применится, и схемы разойдутся
- goose удалит её
- это вызовет ошибку компиляции
- ничего плохого
> Исправления делаются новой миграцией.
```
