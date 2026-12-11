// Package shutdown — практическая задача: graceful shutdown HTTP-сервера.
//
// Kubernetes при остановке пода шлёт SIGTERM и ждёт terminationGracePeriodSeconds
// (по умолчанию 30 с). Сервис должен перестать принимать новые соединения,
// дождаться текущих запросов и выйти.
package shutdown

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Run обслуживает запросы на ln, пока не отменят ctx, затем даёт
// активным запросам до grace времени на завершение.
func Run(ctx context.Context, ln net.Listener, h http.Handler, grace time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second, // защита от Slowloris
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err // сервер упал сам
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
