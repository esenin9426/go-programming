package gateway_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"iter"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
	"github.com/esenin9426/go-programming/examples/observability/obs"
	"github.com/esenin9426/go-programming/examples/platform/gateway"
	"github.com/esenin9426/go-programming/examples/platform/keys"
	"github.com/esenin9426/go-programming/examples/platform/ratelimit"
	"github.com/esenin9426/go-programming/examples/platform/usage"
	"github.com/esenin9426/go-programming/examples/security/authz"
)

type env struct {
	url    string
	health *health.Server
	now    *time.Time
	dev    string // ключ разработчика команды red, 3 запроса в минуту
	viewer string // ключ наблюдателя команды red
	blue   string // ключ разработчика команды blue

	metrics *prometheus.Registry
}

// newEnv поднимает настоящий inferd в памяти (bufconn) и шлюз в httptest.
func newEnv(t *testing.T, model inference.Model) *env {
	t.Helper()
	srv := grpc.NewServer()
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: model})
	hs := health.NewServer()
	healthpb.RegisterHealthServer(srv, hs)
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///inferd",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	e := &env{health: hs}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	e.now = &now
	dev, devKey := keys.Generate("k-dev", "red", []string{"developer"}, 3)
	viewer, viewerKey := keys.Generate("k-view", "red", []string{"viewer"}, 60)
	blue, blueKey := keys.Generate("k-blue", "blue", []string{"developer"}, 60)
	e.dev, e.viewer, e.blue = dev, viewer, blue

	gw := &gateway.Server{
		Keys:      keys.NewStore(devKey, viewerKey, blueKey),
		Limiter:   ratelimit.New(func() time.Time { return *e.now }),
		Usage:     usage.NewRecorder(),
		Inference: inferencev1.NewInferenceServiceClient(conn),
		Health:    healthpb.NewHealthClient(conn),
		Policy:    authz.Default,
		LLM:       obs.NewLLMMetrics(prometheus.NewRegistry()),
		Log:       slog.New(slog.DiscardHandler),
		Timeout:   5 * time.Second,
	}
	e.metrics = prometheus.NewRegistry()
	mux := http.NewServeMux()
	gw.Register(mux)
	ts := httptest.NewServer(obs.NewHTTPMetrics(e.metrics).Wrap(mux))
	t.Cleanup(ts.Close)
	e.url = ts.URL
	return e
}

func (e *env) do(t *testing.T, method, path, key, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequestWithContext(t.Context(), method, e.url+path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

const chatBody = `{"model":"qwen","messages":[{"role":"user","content":"привет мир"}]}`

func TestChat(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	resp := e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody)
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("code = %d: %s", resp.StatusCode, b)
	}
	// Метрика — по шаблону маршрута, а не по общему префиксу.
	if n := chatOK(t, e.metrics); n != 1 {
		t.Errorf("http_requests_total{route=\"POST /v1/chat\",code=\"200\"} = %v", n)
	}
	var got struct {
		Content string
		Usage   struct{ PromptTokens, CompletionTokens int } `json:"usage"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&got)
	if got.Content != "user: привет мир" {
		t.Errorf("content = %q", got.Content)
	}
}

func TestAuthAndRoles(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	for _, c := range []struct {
		name, key string
		want      int
	}{
		{"без ключа", "", http.StatusUnauthorized},
		{"чужой формат", "abc", http.StatusUnauthorized},
		{"неизвестный ключ", keys.Prefix + "AAAAAAAAAAAAAAAAAAAAAAAAAA", http.StatusUnauthorized},
		{"viewer не может вызывать модель", e.viewer, http.StatusForbidden},
	} {
		if resp := e.do(t, http.MethodPost, "/v1/chat", c.key, chatBody); resp.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, resp.StatusCode, c.want)
		}
	}
}

func TestRateLimit(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	for i := range 3 {
		if resp := e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody); resp.StatusCode != http.StatusOK {
			t.Fatalf("запрос %d: %d", i+1, resp.StatusCode)
		}
	}
	resp := e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody)
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") != "20" {
		t.Fatalf("4-й запрос: %d, Retry-After=%q; want 429 и 20 с (3 в минуту)", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	*e.now = e.now.Add(20 * time.Second) // жетон восстановился
	if resp := e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody); resp.StatusCode != http.StatusOK {
		t.Fatalf("через 20 с: %d", resp.StatusCode)
	}
	// Лимит — на ключ: ключ другой команды не затронут.
	if resp := e.do(t, http.MethodPost, "/v1/chat", e.blue, chatBody); resp.StatusCode != http.StatusOK {
		t.Fatalf("другой ключ: %d", resp.StatusCode)
	}
}

func TestStreamSSE(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	resp := e.do(t, http.MethodPost, "/v1/chat", e.dev,
		`{"model":"qwen","stream":true,"messages":[{"role":"user","content":"раз два"}]}`)
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var events []string
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
			events = append(events, data)
		}
	}
	want := []string{`{"token":"user:"}`, `{"token":" раз"}`, `{"token":" два"}`,
		`{"usage":{"prompt_tokens":3,"completion_tokens":3}}`, `[DONE]`}
	if strings.Join(events, "|") != strings.Join(want, "|") {
		t.Errorf("события:\n%q\nwant:\n%q", events, want)
	}
}

func TestUsageIsolatedByTeam(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody)
	e.do(t, http.MethodPost, "/v1/chat", e.blue, chatBody)
	e.do(t, http.MethodPost, "/v1/chat", e.blue, chatBody)

	var rows []usage.Row
	resp := e.do(t, http.MethodGet, "/v1/usage", e.viewer, "")
	_ = json.NewDecoder(resp.Body).Decode(&rows)
	if len(rows) != 1 || rows[0].Team != "red" || rows[0].Requests != 1 || rows[0].CompletionTokens != 3 {
		t.Errorf("red видит: %+v", rows)
	}
}

type failing struct{ code codes.Code }

func (f failing) Generate(context.Context, string, int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) { yield("", status.Error(f.code, "boom")) }
}

func TestInferenceErrors(t *testing.T) {
	for code, want := range map[codes.Code]int{
		codes.Unavailable:       http.StatusServiceUnavailable,
		codes.ResourceExhausted: http.StatusTooManyRequests,
		codes.Internal:          http.StatusBadGateway,
	} {
		e := newEnv(t, failing{code})
		if resp := e.do(t, http.MethodPost, "/v1/chat", e.dev, chatBody); resp.StatusCode != want {
			t.Errorf("%v: %d, want %d", code, resp.StatusCode, want)
		}
		// И в стриме: ошибка до первого токена — обычный код HTTP, а не SSE.
		resp := e.do(t, http.MethodPost, "/v1/chat", e.blue,
			`{"model":"qwen","stream":true,"messages":[{"role":"user","content":"x"}]}`)
		if resp.StatusCode != want {
			t.Errorf("stream %v: %d, want %d", code, resp.StatusCode, want)
		}
	}
}

func TestBadRequest(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	for _, body := range []string{`{`, `{"model":"q"}`, `{"model":"q","messages":[],"extra":1}`, `{"model":"q","messages":[{"role":"user","content":"x"}],"max_tokens":-1}`} {
		if resp := e.do(t, http.MethodPost, "/v1/chat", e.blue, body); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: %d", body, resp.StatusCode)
		}
	}
}

func TestProbes(t *testing.T) {
	e := newEnv(t, inference.Echo{})
	if resp := e.do(t, http.MethodGet, "/readyz", "", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz: %d", resp.StatusCode)
	}
	e.health.Shutdown() // inferd останавливается
	if resp := e.do(t, http.MethodGet, "/readyz", "", ""); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("readyz после остановки inferd: %d", resp.StatusCode)
	}
	if resp := e.do(t, http.MethodGet, "/livez", "", ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("livez: %d — живость не зависит от соседей", resp.StatusCode)
	}
}

// chatOK — значение http_requests_total для успешного POST /v1/chat.
func chatOK(t *testing.T, reg *prometheus.Registry) float64 {
	t.Helper()
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, mf := range mfs {
		for _, m := range mf.GetMetric() {
			if mf.GetName() == "http_requests_total" && label(m, "route") == "POST /v1/chat" && label(m, "code") == "200" {
				return m.GetCounter().GetValue()
			}
		}
	}
	return 0
}

func label(m *dto.Metric, name string) string {
	for _, l := range m.GetLabel() {
		if l.GetName() == name {
			return l.GetValue()
		}
	}
	return ""
}

// counting — модель, которая считает выданные токены и замечает отмену.
type counting struct {
	produced  atomic.Int32
	cancelled chan struct{}
}

func (m *counting) Generate(ctx context.Context, _ string, _ int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		for {
			select {
			case <-ctx.Done():
				close(m.cancelled)
				return
			case <-time.After(10 * time.Millisecond):
			}
			m.produced.Add(1)
			if !yield("tok ", nil) {
				return
			}
		}
	}
}

// Клиент закрыл соединение посреди стрима — отмена доходит через шлюз
// и gRPC до модели, и генерация останавливается.
func TestClientDisconnectStopsGeneration(t *testing.T) {
	m := &counting{cancelled: make(chan struct{})}
	e := newEnv(t, m)
	ctx, cancel := context.WithCancel(t.Context())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, e.url+"/v1/chat",
		strings.NewReader(`{"model":"qwen","stream":true,"messages":[{"role":"user","content":"x"}]}`))
	req.Header.Set("Authorization", "Bearer "+e.blue)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(resp.Body)
	for range 3 { // получили несколько токенов
		sc.Scan()
		sc.Scan()
	}
	cancel()
	resp.Body.Close()
	select {
	case <-m.cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("модель продолжает генерацию после ухода клиента")
	}
	n := m.produced.Load()
	time.Sleep(100 * time.Millisecond)
	if m.produced.Load() != n {
		t.Fatal("токены генерируются после отмены")
	}
	t.Logf("сгенерировано токенов до остановки: %d", n)
}
