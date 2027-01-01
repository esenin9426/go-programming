// Package ask — сервис «вопрос — ответ по базе знаний» из модуля 11:
// поиск, вызов модели, а вокруг — спаны, метрики и логи.
package ask

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/esenin9426/go-programming/examples/observability/obs"
)

// Answer — ответ модели с расходом токенов.
type Answer struct {
	Text             string
	PromptTokens     int
	CompletionTokens int
}

// Completer — модель. В askd это gRPC-клиент к inferd, в тестах — фейк.
type Completer interface {
	Complete(ctx context.Context, prompt string) (Answer, error)
}

// Retriever — поиск по базе знаний.
type Retriever interface {
	Search(ctx context.Context, query string, k int) ([]string, error)
}

type Service struct {
	Retriever Retriever
	Model     Completer
	ModelName string
	LLM       *obs.LLMMetrics
	Log       *slog.Logger
}

const tracerName = "github.com/esenin9426/go-programming/examples/observability/ask"

// Register добавляет маршруты сервиса.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/ask", s.ask)
}

type askRequest struct {
	Question string `json:"question"`
}

type askResponse struct {
	Answer  string   `json:"answer"`
	Sources []string `json:"sources"`
}

func (s *Service) ask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req askRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil || strings.TrimSpace(req.Question) == "" {
		http.Error(w, `{"error":"нужно поле question"}`, http.StatusBadRequest)
		return
	}

	docs, err := s.retrieve(ctx, req.Question)
	if err != nil {
		s.Log.ErrorContext(ctx, "поиск", "err", err)
		http.Error(w, `{"error":"поиск недоступен"}`, http.StatusServiceUnavailable)
		return
	}
	ans, err := s.complete(ctx, prompt(req.Question, docs))
	if err != nil {
		s.Log.ErrorContext(ctx, "модель", "err", err)
		http.Error(w, `{"error":"модель недоступна"}`, http.StatusBadGateway)
		return
	}
	s.Log.InfoContext(ctx, "ответ",
		"docs", len(docs),
		"prompt_tokens", ans.PromptTokens,
		"completion_tokens", ans.CompletionTokens)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(askResponse{Answer: ans.Text, Sources: docs})
}

// retrieve — отдельный спан для поиска: в трейсе видно, сколько времени
// ушло на поиск, а сколько на модель.
func (s *Service) retrieve(ctx context.Context, q string) ([]string, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "retrieve")
	defer span.End()
	docs, err := s.Retriever.Search(ctx, q, 3)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "search failed")
		return nil, err
	}
	span.SetAttributes(attribute.Int("retrieve.docs", len(docs)))
	return docs, nil
}

// complete — спан вызова модели с атрибутами из соглашений OpenTelemetry для
// генеративного AI (gen_ai.*) и метрики токенов.
func (s *Service) complete(ctx context.Context, p string) (Answer, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "chat "+s.ModelName,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("gen_ai.operation.name", "chat"),
			attribute.String("gen_ai.request.model", s.ModelName),
		))
	defer span.End()

	start := time.Now()
	ans, err := s.Model.Complete(ctx, p)
	s.LLM.Duration.WithLabelValues(s.ModelName, status.Code(err).String()).Observe(time.Since(start).Seconds())
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "llm failed")
		return Answer{}, err
	}
	span.SetAttributes(
		attribute.Int("gen_ai.usage.input_tokens", ans.PromptTokens),
		attribute.Int("gen_ai.usage.output_tokens", ans.CompletionTokens),
	)
	s.LLM.Tokens.WithLabelValues(s.ModelName, "prompt").Add(float64(ans.PromptTokens))
	s.LLM.Tokens.WithLabelValues(s.ModelName, "completion").Add(float64(ans.CompletionTokens))
	return ans, nil
}

func prompt(q string, docs []string) string {
	var b strings.Builder
	b.WriteString("Ответь на вопрос по фрагментам.\n")
	for _, d := range docs {
		b.WriteString("- " + d + "\n")
	}
	b.WriteString("Вопрос: " + q)
	return b.String()
}

// Docs — простейший поиск: документы, в которых есть слова вопроса.
type Docs []string

func (d Docs) Search(ctx context.Context, q string, k int) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Слова без знаков препинания: "горутина?" должна находить "горутина".
	words := strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	type hit struct {
		doc   string
		score int
	}
	var hits []hit
	for _, doc := range d {
		low, score := strings.ToLower(doc), 0
		for _, w := range words {
			if len([]rune(w)) > 3 && strings.Contains(low, w) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{doc, score})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return b.score - a.score })
	out := make([]string, 0, k)
	for _, h := range hits[:min(k, len(hits))] {
		out = append(out, h.doc)
	}
	return out, nil
}

// ErrUnavailable — пример ошибки модели для тестов.
var ErrUnavailable = status.Error(grpccodes.Unavailable, "model overloaded")
