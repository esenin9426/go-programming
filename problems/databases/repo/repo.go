// Package repo — практическая задача: репозиторий поверх PostgreSQL на pgx v5.
//
// Условие: таблица notes(id, title, body, tags, created_at). Реализовать
// Create, Get (ErrNotFound, если нет), ListByTag с пагинацией по курсору,
// BulkInsert через COPY и перенос заметок между авторами в транзакции.
package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const Schema = `
CREATE TABLE IF NOT EXISTS notes (
    id         BIGSERIAL PRIMARY KEY,
    author     TEXT        NOT NULL,
    title      TEXT        NOT NULL,
    body       TEXT        NOT NULL DEFAULT '',
    tags       TEXT[]      NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS notes_tags_gin ON notes USING GIN (tags);`

var ErrNotFound = errors.New("note not found")

type Note struct {
	ID        int64     `db:"id"`
	Author    string    `db:"author"`
	Title     string    `db:"title"`
	Body      string    `db:"body"`
	Tags      []string  `db:"tags"`
	CreatedAt time.Time `db:"created_at"`
}

type Repo struct {
	pool *pgxpool.Pool
}

// Open создаёт пул соединений. DSN вида
// postgres://user:pass@localhost:5432/app?sslmode=disable&pool_max_conns=10
func Open(ctx context.Context, dsn string) (*Repo, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &Repo{pool: pool}, nil
}

func (r *Repo) Close() { r.pool.Close() }

func (r *Repo) Migrate(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, Schema)
	return err
}

// Create — параметры только через $1, $2… Никогда не склеивайте SQL из строк!
func (r *Repo) Create(ctx context.Context, n Note) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO notes (author, title, body, tags) VALUES ($1, $2, $3, $4) RETURNING id`,
		n.Author, n.Title, n.Body, n.Tags,
	).Scan(&id)
	return id, err
}

func (r *Repo) Get(ctx context.Context, id int64) (Note, error) {
	rows, _ := r.pool.Query(ctx, `SELECT id, author, title, body, tags, created_at FROM notes WHERE id = $1`, id)
	n, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Note])
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

// ListByTag — keyset-пагинация: «дай следующие limit записей после afterID».
// В отличие от OFFSET, не замедляется на глубоких страницах.
func (r *Repo) ListByTag(ctx context.Context, tag string, afterID int64, limit int) ([]Note, error) {
	rows, _ := r.pool.Query(ctx, `
		SELECT id, author, title, body, tags, created_at
		FROM notes
		WHERE $1 = ANY(tags) AND id > $2
		ORDER BY id
		LIMIT $3`, tag, afterID, limit)
	return pgx.CollectRows(rows, pgx.RowToStructByName[Note])
}

// BulkInsert — протокол COPY: в разы быстрее пачки INSERT-ов.
func (r *Repo) BulkInsert(ctx context.Context, notes []Note) (int64, error) {
	return r.pool.CopyFrom(ctx,
		pgx.Identifier{"notes"},
		[]string{"author", "title", "body", "tags"},
		pgx.CopyFromSlice(len(notes), func(i int) ([]any, error) {
			n := notes[i]
			return []any{n.Author, n.Title, n.Body, n.Tags}, nil
		}),
	)
}

// TransferAll переносит все заметки автора from к to атомарно.
// pgx.BeginFunc: COMMIT, если функция вернула nil, иначе ROLLBACK.
func (r *Repo) TransferAll(ctx context.Context, from, to string) (int64, error) {
	var moved int64
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notes WHERE author = $1)`, from).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		tag, err := tx.Exec(ctx, `UPDATE notes SET author = $2 WHERE author = $1`, from, to)
		moved = tag.RowsAffected()
		return err
	})
	return moved, err
}
