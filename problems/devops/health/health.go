// Package health — практическая задача: liveness и readiness пробы для Kubernetes.
//
//	/livez  — процесс жив (без проверки зависимостей! иначе падение БД
//	          приведёт к рестарту всех подов).
//	/readyz — под готов принимать трафик: все зависимости отвечают.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Checker проверяет одну зависимость (БД, кэш, внешний API).
type Checker func(ctx context.Context) error

type Handler struct {
	checks   map[string]Checker
	timeout  time.Duration
	draining atomic.Bool
}

func New(timeout time.Duration, checks map[string]Checker) *Handler {
	return &Handler{checks: checks, timeout: timeout}
}

// Drain переводит readiness в «не готов» — вызывается в начале graceful shutdown,
// чтобы балансировщик успел убрать под из Endpoints.
func (h *Handler) Drain() { h.draining.Store(true) }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /readyz", h.ready)
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if h.draining.Load() {
		http.Error(w, "draining", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	// Проверки идут параллельно: общее время ≈ самой медленной, а не сумме.
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results = make(map[string]string, len(h.checks))
		failed  bool
	)
	for name, check := range h.checks {
		wg.Go(func() {
			status := "ok"
			if err := check(ctx); err != nil {
				status = err.Error()
			}
			mu.Lock()
			results[name] = status
			failed = failed || status != "ok"
			mu.Unlock()
		})
	}
	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	if failed {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(results)
}
