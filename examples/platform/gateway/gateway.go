// Package gateway — HTTP-шлюз AI-платформы (модуль 16): ключи API, права,
// лимиты, учёт токенов и стриминг ответа модели, которая работает в
// отдельном сервисе inferd за gRPC.
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/observability/obs"
	"github.com/esenin9426/go-programming/examples/platform/keys"
	"github.com/esenin9426/go-programming/examples/platform/ratelimit"
	"github.com/esenin9426/go-programming/examples/platform/usage"
	"github.com/esenin9426/go-programming/examples/security/authz"
)

// KeyStore — хранилище ключей; объявлено здесь, у потребителя.
type KeyStore interface {
	Lookup(secret string) (keys.Key, error)
}

type Server struct {
	Keys      KeyStore
	Limiter   *ratelimit.Limiter
	Usage     *usage.Recorder
	Inference inferencev1.InferenceServiceClient
	Health    healthpb.HealthClient
	Policy    authz.Policy
	LLM       *obs.LLMMetrics
	Log       *slog.Logger
	// Timeout — общий дедлайн генерации; уходит в inferd по gRPC.
	Timeout time.Duration
}

// Register добавляет маршруты в mux. Каждый маршрут API обёрнут отдельно:
// шаблон маршрута остаётся у mux, и метрики с трейсами видят
// "POST /v1/chat", а не общий префикс. Публичные — только пробы.
func (s *Server) Register(mux *http.ServeMux) {
	protect := func(perm authz.Permission, h http.HandlerFunc) http.Handler {
		return s.authenticate(s.rateLimit(s.Policy.Require(perm, h)))
	}
	mux.Handle("POST /v1/chat", protect(authz.ChatInvoke, s.chat))
	mux.Handle("GET /v1/usage", protect(authz.UsageRead, s.usage))
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", s.readyz)
}

// --- middleware ---

type keyCtx struct{}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeErr(w, http.StatusUnauthorized, "нужен заголовок Authorization: Bearer <ключ>")
			return
		}
		k, err := s.Keys.Lookup(secret)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "неверный ключ")
			return
		}
		ctx := authz.WithPrincipal(r.Context(), k.Principal())
		ctx = context.WithValue(ctx, keyCtx{}, k)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := r.Context().Value(keyCtx{}).(keys.Key)
		if ok, wait := s.Limiter.Allow(k.ID, k.RPM); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			writeErr(w, http.StatusTooManyRequests, "превышен лимит запросов ключа")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- POST /v1/chat ---

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	Stream    bool      `json:"stream"`
	MaxTokens int32     `json:"max_tokens"`
}

type usageDTO struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type chatResponse struct {
	Model   string   `json:"model"`
	Content string   `json:"content"`
	Usage   usageDTO `json:"usage"`
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "неверный JSON: "+err.Error())
		return
	}
	if req.Model == "" || len(req.Messages) == 0 {
		writeErr(w, http.StatusBadRequest, "нужны поля model и messages")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.Timeout)
	defer cancel()
	k := r.Context().Value(keyCtx{}).(keys.Key)
	prompt := promptOf(req.Messages)

	if req.Stream {
		s.stream(ctx, w, k, req, prompt)
		return
	}
	start := time.Now()
	resp, err := s.Inference.Complete(ctx, &inferencev1.CompleteRequest{
		Model: req.Model, Prompt: prompt, MaxTokens: req.MaxTokens,
	})
	s.LLM.Duration.WithLabelValues(req.Model, status.Code(err).String()).Observe(time.Since(start).Seconds())
	if err != nil {
		s.fail(ctx, w, err)
		return
	}
	u := s.account(k, req.Model, resp.GetUsage())
	writeJSON(w, http.StatusOK, chatResponse{Model: req.Model, Content: resp.GetText(), Usage: u})
}

// stream пересылает токены из gRPC-стрима в Server-Sent Events.
func (s *Server) stream(ctx context.Context, w http.ResponseWriter, k keys.Key, req chatRequest, prompt string) {
	start := time.Now()
	st, err := s.Inference.StreamComplete(ctx, &inferencev1.StreamCompleteRequest{
		Model: req.Model, Prompt: prompt, MaxTokens: req.MaxTokens,
	})
	if err != nil {
		s.fail(ctx, w, err)
		return
	}
	// Первое сообщение читаем до заголовков ответа: ошибка gRPC приходит
	// из Recv, и пока ничего не отправлено, её можно вернуть обычным кодом HTTP.
	first, err := st.Recv()
	if err != nil {
		s.fail(ctx, w, err)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)

	code := codes.OK
	for msg := first; ; {
		switch ev := msg.GetEvent().(type) {
		case *inferencev1.StreamCompleteResponse_Token:
			sse(w, map[string]string{"token": ev.Token})
		case *inferencev1.StreamCompleteResponse_Usage:
			sse(w, map[string]usageDTO{"usage": s.account(k, req.Model, ev.Usage)})
		}
		if err := rc.Flush(); err != nil {
			code = codes.Canceled // клиент ушёл; ctx отменится, и inferd остановит генерацию
			break
		}
		msg, err = st.Recv()
		if errors.Is(err, io.EOF) {
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			_ = rc.Flush()
			break
		}
		if err != nil {
			// Заголовки уже отправлены: ошибку можно сообщить только событием.
			code = status.Code(err)
			sse(w, map[string]string{"error": status.Convert(err).Message()})
			_ = rc.Flush()
			s.Log.WarnContext(ctx, "стрим прерван", "err", err)
			break
		}
	}
	s.LLM.Duration.WithLabelValues(req.Model, code.String()).Observe(time.Since(start).Seconds())
}

func (s *Server) account(k keys.Key, model string, u *inferencev1.Usage) usageDTO {
	d := usageDTO{PromptTokens: int(u.GetPromptTokens()), CompletionTokens: int(u.GetCompletionTokens())}
	s.Usage.Record(usage.Event{Team: k.Team, KeyID: k.ID, Model: model, PromptTokens: d.PromptTokens, CompletionTokens: d.CompletionTokens})
	s.LLM.Tokens.WithLabelValues(model, "prompt").Add(float64(d.PromptTokens))
	s.LLM.Tokens.WithLabelValues(model, "completion").Add(float64(d.CompletionTokens))
	return d
}

// fail переводит статус gRPC в код HTTP. Внутренние детали клиенту не
// уходят — только в лог.
func (s *Server) fail(ctx context.Context, w http.ResponseWriter, err error) {
	st := status.Convert(err)
	switch st.Code() {
	case codes.InvalidArgument:
		writeErr(w, http.StatusBadRequest, st.Message())
	case codes.ResourceExhausted:
		writeErr(w, http.StatusTooManyRequests, "модель перегружена")
	case codes.DeadlineExceeded:
		writeErr(w, http.StatusGatewayTimeout, "модель не ответила вовремя")
	case codes.Canceled:
		// клиент ушёл, отвечать некому
	case codes.Unavailable:
		w.Header().Set("Retry-After", "5")
		writeErr(w, http.StatusServiceUnavailable, "модель временно недоступна")
	default:
		s.Log.ErrorContext(ctx, "inference", "code", st.Code().String(), "err", st.Message())
		writeErr(w, http.StatusBadGateway, "ошибка сервиса модели")
	}
}

// --- GET /v1/usage ---

func (s *Server) usage(w http.ResponseWriter, r *http.Request) {
	p, _ := authz.FromContext(r.Context())
	writeJSON(w, http.StatusOK, s.Usage.Team(p.Tenant))
}

// --- пробы ---

// readyz готов, только если inferd отвечает SERVING: Kubernetes не пошлёт
// трафик в шлюз, который не может его обслужить.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	// WaitForReady: дождаться соединения, а не падать сразу, пока оно
	// устанавливается (grpc.NewClient подключается лениво).
	resp, err := s.Health.Check(ctx, &healthpb.HealthCheckRequest{}, grpc.WaitForReady(true))
	if err != nil || resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		writeErr(w, http.StatusServiceUnavailable, "inference не готов")
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- утилиты ---

func promptOf(msgs []message) string {
	var b strings.Builder
	for _, m := range msgs {
		fmt.Fprintf(&b, "%s: %s\n", m.Role, m.Content)
	}
	return b.String()
}

func sse(w io.Writer, v any) {
	b, _ := json.Marshal(v)
	fmt.Fprintf(w, "data: %s\n\n", b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
