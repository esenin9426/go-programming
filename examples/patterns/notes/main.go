// Сервис заметок — пример слоистой архитектуры на Go:
//
//	internal/note     — предметная область и сценарии (не знает про HTTP и БД)
//	internal/memory   — реализация хранилища
//	internal/httpapi  — HTTP-транспорт
//	main.go           — «корень композиции»: здесь создаются и связываются зависимости
//
//	go run ./examples/patterns/notes
//	curl -H 'X-User: ann' -d '{"title":"Привет"}' localhost:8093/notes
//	curl -H 'X-User: ann' localhost:8093/notes
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/httpapi"
	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/memory"
	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/note"
)

func main() {
	if err := run(); err != nil {
		slog.Error("сервис остановлен с ошибкой", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Вся «магия DI» — четыре строки. Заменить хранилище на PostgreSQL —
	// значит поменять одну из них.
	repo := memory.New()
	svc := note.NewService(repo, time.Now)
	handler := httpapi.New(svc, log)

	srv := &http.Server{Addr: ":8093", Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()
	log.Info("слушаю", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
