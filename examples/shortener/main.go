// Сервис сокращения ссылок — «боевой» пример для модулей про Docker и Kubernetes:
// конфигурация из переменных окружения, JSON-логи, пробы и graceful shutdown.
package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/esenin9426/go-programming/problems/devops/health"
	"github.com/esenin9426/go-programming/problems/devops/shutdown"
	"github.com/esenin9426/go-programming/problems/libraries/shortenerhttp"
)

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	addr := getenv("ADDR", ":8080")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	hc := health.New(time.Second, map[string]health.Checker{
		// здесь были бы проверки БД: func(ctx) error { return pool.Ping(ctx) }
	})
	mux := http.NewServeMux()
	hc.Register(mux)
	mux.Handle("/", shortenerhttp.New(log).Routes())

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
	log.Info("started", "addr", addr)

	// При SIGTERM сначала «гасим» readiness, ждём, пока балансировщик
	// перестанет слать трафик, и только потом закрываем сервер.
	srvCtx, cancelSrv := context.WithCancel(context.Background())
	go func() {
		<-ctx.Done()
		hc.Drain()
		time.Sleep(5 * time.Second)
		cancelSrv()
	}()
	if err := shutdown.Run(srvCtx, ln, mux, 20*time.Second); err != nil {
		log.Error("server", "err", err)
		os.Exit(1)
	}
	log.Info("stopped gracefully")
}
