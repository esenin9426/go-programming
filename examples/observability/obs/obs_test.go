package obs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/esenin9426/go-programming/examples/observability/obs"
)

func TestLoggerAddsTraceIDAndRedacts(t *testing.T) {
	tp := sdktrace.NewTracerProvider()
	ctx, span := tp.Tracer("test").Start(t.Context(), "op")
	defer span.End()

	var buf bytes.Buffer
	log := obs.NewLogger(&buf, slog.LevelInfo).With("service", "askd") // With не должен терять TraceHandler
	log.InfoContext(ctx, "вход", "password", "hunter2", "prompt_tokens", 42, "key", obs.Secret("sk-123"))

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["trace_id"] != span.SpanContext().TraceID().String() {
		t.Errorf("trace_id = %v", rec["trace_id"])
	}
	if rec["password"] != "[REDACTED]" || rec["key"] != "[REDACTED]" {
		t.Errorf("секрет попал в лог: %s", buf.String())
	}
	if rec["prompt_tokens"] != float64(42) {
		t.Errorf("prompt_tokens = %v: обычное поле не должно скрываться", rec["prompt_tokens"])
	}

	buf.Reset()
	log.Info("без контекста")
	if strings.Contains(buf.String(), "trace_id") {
		t.Errorf("trace_id без спана: %s", buf.String())
	}
}

func TestHTTPMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "0" {
			http.Error(w, "нет", http.StatusNotFound)
		}
	})
	h := obs.NewHTTPMetrics(reg).Wrap(mux)
	for _, path := range []string{"/notes/1", "/notes/2", "/notes/0", "/nope"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	// Ожидаемый вывод в формате Prometheus: маршрут — шаблон, а не путь.
	want := `
# HELP http_requests_total HTTP-запросы по маршруту и коду ответа.
# TYPE http_requests_total counter
http_requests_total{code="200",method="GET",route="GET /notes/{id}"} 2
http_requests_total{code="404",method="GET",route="GET /notes/{id}"} 1
http_requests_total{code="404",method="GET",route="unmatched"} 1
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "http_requests_total"); err != nil {
		t.Error(err)
	}
	if n := testutil.CollectAndCount(reg, "http_request_duration_seconds"); n != 2 {
		t.Errorf("рядов гистограммы: %d, want 2", n)
	}
}

// Трейс проходит через два сервиса: клиент с otelhttp.NewTransport кладёт
// заголовок traceparent, сервер с otelhttp.NewHandler продолжает трейс.
func TestPropagation(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prop := propagation.TraceContext{}
	opts := []otelhttp.Option{otelhttp.WithTracerProvider(tp), otelhttp.WithPropagators(prop)}

	var gotHeader string
	backend := httptest.NewServer(otelhttp.NewHandler(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("traceparent")
	}), "backend", opts...))
	defer backend.Close()

	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport, opts...)}
	front := httptest.NewServer(otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, backend.URL, nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Error(err)
			return
		}
		resp.Body.Close()
	}), "front", opts...))
	defer front.Close()

	resp, err := http.Get(front.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	_ = tp.ForceFlush(context.Background())

	spans := rec.Ended()
	if len(spans) != 3 { // сервер front, клиент front→backend, сервер backend
		t.Fatalf("спанов: %d, want 3", len(spans))
	}
	trace := spans[0].SpanContext().TraceID()
	for _, s := range spans {
		if s.SpanContext().TraceID() != trace {
			t.Errorf("спан %q в другом трейсе", s.Name())
		}
	}
	if !strings.Contains(gotHeader, trace.String()) {
		t.Errorf("traceparent = %q, want trace %s", gotHeader, trace)
	}
}
