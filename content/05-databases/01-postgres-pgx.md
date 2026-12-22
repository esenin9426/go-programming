---
title: PostgreSQL и pgx
description: Пул соединений pgxpool, запросы и сканирование, CollectRows, транзакции, COPY, обработка ошибок Postgres.
---

[`pgx`](https://github.com/jackc/pgx) — самый популярный и быстрый драйвер PostgreSQL для Go. У него два интерфейса: собственный (быстрее, поддерживает все типы Postgres) и совместимый с `database/sql` (`pgx/v5/stdlib`) для библиотек, которые требуют `*sql.DB`. Используйте собственный, если нет причин иначе.

## Пул соединений

```go
pool, err := pgxpool.New(ctx, "postgres://app:app@localhost:5432/app?sslmode=disable&pool_max_conns=10")
if err != nil {
	return err
}
defer pool.Close()
if err := pool.Ping(ctx); err != nil {
	return err
}
```

`pgxpool.Pool` безопасен для конкурентного использования — создайте **один** на приложение и передавайте в репозитории.

## Запросы

```go
// Одна строка
var title string
err := pool.QueryRow(ctx, `SELECT title FROM notes WHERE id = $1`, id).Scan(&title)
if errors.Is(err, pgx.ErrNoRows) { /* не найдено */ }

// Изменение
tag, err := pool.Exec(ctx, `DELETE FROM notes WHERE author = $1`, author)
fmt.Println(tag.RowsAffected())

// Много строк — сразу в структуры
rows, _ := pool.Query(ctx, `SELECT id, author, title, body, tags, created_at FROM notes WHERE author = $1`, author)
notes, err := pgx.CollectRows(rows, pgx.RowToStructByName[Note]) // по тегам `db:"..."`
```

**Только плейсхолдеры `$1, $2…`.** Склейка SQL из пользовательского ввода — SQL-инъекция. Имена таблиц и колонок плейсхолдерами не передаются: если они динамические, выбирайте из белого списка, а экранирование делайте через `pgx.Identifier{...}.Sanitize()`.

pgx сам преобразует типы Go и Postgres: `[]string` ↔ `TEXT[]`, `time.Time` ↔ `TIMESTAMPTZ`, `map[string]any`/структуры ↔ `JSONB`, `pgtype.*` для NULL-значений (или указатели: `*string` = NULL-able).

## Транзакции

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `UPDATE accounts SET balance = balance - $2 WHERE id = $1`, from, amount); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1`, to, amount); err != nil {
		return err
	}
	return nil // COMMIT; любая ошибка или паника → ROLLBACK
})
```

Уровень изоляции — `pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})`. На `Serializable` будьте готовы повторить транзакцию при ошибке `40001` (serialization_failure).

## Ошибки Postgres

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) {
	switch pgErr.Code {
	case "23505": // unique_violation
		return ErrAlreadyExists
	case "23503": // foreign_key_violation
		return ErrInvalidReference
	}
}
```

Коды — в документации PostgreSQL, раздел «Error Codes»; удобные константы есть в `github.com/jackc/pgerrcode`.

## Массовая вставка: COPY

```go
n, err := pool.CopyFrom(ctx,
	pgx.Identifier{"notes"},
	[]string{"author", "title", "tags"},
	pgx.CopyFromSlice(len(notes), func(i int) ([]any, error) {
		return []any{notes[i].Author, notes[i].Title, notes[i].Tags}, nil
	}))
```

COPY быстрее пачки `INSERT` на порядок. Для умеренных объёмов есть `pgx.Batch` — несколько запросов за один сетевой раунд.

## Пагинация

`OFFSET 100000` заставляет базу прочитать и выбросить 100 000 строк. **Keyset-пагинация** использует индекс:

```sql
SELECT ... FROM notes WHERE id > $1 ORDER BY id LIMIT $2
```

Клиенту отдаётся «курсор» — последний `id` страницы. Реализовано в `ListByTag` [практикума](/databases/practice/#репозиторий-заметок-на-pgx).

## Контекст и таймауты

Каждый метод pgx принимает `ctx`: отмена контекста отправит Postgres команду отмены запроса. Передавайте `r.Context()` из HTTP-обработчика — если клиент ушёл, тяжёлый запрос не будет напрасно грузить базу.

## pgvector

Расширение [`pgvector`](https://github.com/pgvector/pgvector) превращает Postgres в векторную БД — это основа RAG в [модуле 15](/ai/embeddings-rag/). Образ `pgvector/pgvector` в нашем `docker-compose.yml` уже содержит его.

```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE TABLE chunks (id BIGSERIAL PRIMARY KEY, doc TEXT, body TEXT, embedding vector(768));
CREATE INDEX ON chunks USING hnsw (embedding vector_cosine_ops);
SELECT id, body, 1 - (embedding <=> $1) AS score FROM chunks ORDER BY embedding <=> $1 LIMIT 5;
```

В Go векторы передаются через `github.com/pgvector/pgvector-go` (`pgvector.NewVector([]float32{...})`).

## Упражнение

Фильтры списка приходят от пользователя: тег, строка поиска, курсор, сортировка. Соберите из них запрос так, чтобы значения шли только в аргументы, а сортировка выбиралась из белого списка, — и не забудьте, что `%` и `_` в строке поиска для `ILIKE` тоже нужно экранировать.

@exercise databases/filter

## Проверьте себя

```quiz
? Как правильно передать значение в SQL-запрос через pgx?
- `fmt.Sprintf("WHERE id = %d", id)`
+ `pool.QueryRow(ctx, "SELECT ... WHERE id = $1", id)`
- `"WHERE id = '" + id + "'"`
- `strings.Replace(query, "?", id)`
> Параметры передаются отдельно от текста запроса — это защита от SQL-инъекций.

? Что вернёт `QueryRow(...).Scan(...)`, если строка не найдена?
- `nil` и пустые значения
+ `pgx.ErrNoRows`
- панику
- `sql.ErrNoRows` всегда
> Проверяйте через `errors.Is(err, pgx.ErrNoRows)`.

? Как быстрее всего вставить миллион строк в PostgreSQL через pgx?
- миллион `INSERT` в цикле
+ `CopyFrom` (протокол COPY)
- один `INSERT` с конкатенацией строк
- через `Batch` по одной строке

? Почему пагинация через `OFFSET 100000` медленная?
+ базе приходится прочитать и пропустить все 100 000 строк
- `OFFSET` не поддерживается индексами вообще
- PostgreSQL ограничивает `OFFSET`
- она не медленная
> Альтернатива — keyset-пагинация: `WHERE id > $last ORDER BY id LIMIT 50`.
```
