package ask_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/esenin9426/go-programming/examples/observability/ask"
	"github.com/esenin9426/go-programming/examples/observability/obs"
)

type fakeModel struct{ err error }

func (m fakeModel) Complete(_ context.Context, p string) (ask.Answer, error) {
	if m.err != nil {
		return ask.Answer{}, m.err
	}
	return ask.Answer{Text: "ok", PromptTokens: len(strings.Fields(p)), CompletionTokens: 1}, nil
}

// setup подменяет глобальный TracerProvider, поэтому тесты пакета не
// запускаются параллельно.
func setup(t *testing.T, model ask.Completer) (http.Handler, *tracetest.SpanRecorder, *obs.LLMMetrics) {
	t.Helper()
	rec := tracetest.NewSpanRecorder()
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	llm := obs.NewLLMMetrics(prometheus.NewRegistry())
	svc := &ask.Service{
		Retriever: ask.Docs{"Горутина — лёгкий поток.", "Канал передаёт значения.", "Про горутины и каналы."},
		Model:     model,
		ModelName: "fake",
		LLM:       llm,
		Log:       slog.New(slog.DiscardHandler),
	}
	mux := http.NewServeMux()
	svc.Register(mux)
	return mux, rec, llm
}

func TestAsk(t *testing.T) {
	h, rec, llm := setup(t, fakeModel{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/ask", strings.NewReader(`{"question":"Что такое горутина?"}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d: %s", w.Code, w.Body)
	}
	var resp struct{ Sources []string }
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Sources) != 1 || !strings.HasPrefix(resp.Sources[0], "Горутина") {
		t.Errorf("sources = %q", resp.Sources)
	}

	names := map[string]bool{}
	for _, s := range rec.Ended() {
		names[s.Name()] = true
	}
	if !names["retrieve"] || !names["chat fake"] {
		t.Errorf("спаны: %v", names)
	}
	if got := testutil.ToFloat64(llm.Tokens.WithLabelValues("fake", "completion")); got != 1 {
		t.Errorf("completion tokens = %v", got)
	}
}

func TestAskModelError(t *testing.T) {
	h, rec, llm := setup(t, fakeModel{err: ask.ErrUnavailable})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/ask", strings.NewReader(`{"question":"канал"}`)))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("code = %d", w.Code)
	}
	var failed bool
	for _, s := range rec.Ended() {
		if s.Name() == "chat fake" && s.Status().Code == codes.Error && len(s.Events()) == 1 {
			failed = true // ошибка записана в спан событием exception
		}
	}
	if !failed {
		t.Error("спан модели не помечен ошибкой")
	}
	if n := testutil.CollectAndCount(llm.Duration); n != 1 {
		t.Errorf("рядов llm_request_duration_seconds: %d", n)
	}
	if got := testutil.ToFloat64(llm.Tokens.WithLabelValues("fake", "prompt")); got != 0 {
		t.Errorf("токены при ошибке: %v", got)
	}
}

func TestAskBadRequest(t *testing.T) {
	h, _, _ := setup(t, fakeModel{})
	for _, body := range []string{`{}`, `не json`, `{"question":"   "}`} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/ask", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: code = %d", body, w.Code)
		}
	}
}
