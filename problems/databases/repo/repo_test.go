package repo

import (
	"context"
	"errors"
	"os"
	"testing"
)

// Интеграционный тест: запускается, только если задана переменная PG_DSN.
//
//	docker compose up -d postgres
//	PG_DSN=postgres://app:app@localhost:5432/app?sslmode=disable go test ./problems/databases/repo
func TestRepoIntegration(t *testing.T) {
	dsn := os.Getenv("PG_DSN")
	if dsn == "" {
		t.Skip("PG_DSN не задан — пропускаю интеграционный тест")
	}
	ctx := context.Background()
	r, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	r.pool.Exec(ctx, `TRUNCATE notes`)

	id, err := r.Create(ctx, Note{Author: "ann", Title: "Каналы", Tags: []string{"go", "concurrency"}})
	if err != nil {
		t.Fatal(err)
	}
	n, err := r.Get(ctx, id)
	if err != nil || n.Title != "Каналы" {
		t.Fatalf("Get: %+v %v", n, err)
	}
	if _, err := r.Get(ctx, -1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := r.BulkInsert(ctx, []Note{{Author: "bob", Title: "a", Tags: []string{"go"}}, {Author: "bob", Title: "b", Tags: []string{"go"}}}); err != nil {
		t.Fatal(err)
	}
	page, err := r.ListByTag(ctx, "go", 0, 2)
	if err != nil || len(page) != 2 {
		t.Fatalf("page1: %d %v", len(page), err)
	}
	page2, _ := r.ListByTag(ctx, "go", page[1].ID, 2)
	if len(page2) != 1 {
		t.Fatalf("page2: %d", len(page2))
	}
	if moved, err := r.TransferAll(ctx, "bob", "ann"); err != nil || moved != 2 {
		t.Fatalf("transfer: %d %v", moved, err)
	}
}
