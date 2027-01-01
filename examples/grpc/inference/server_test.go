package inference_test

import (
	"context"
	"errors"
	"io"
	"iter"
	"log/slog"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
)

const testKey = "test-key"

// start поднимает настоящий gRPC-сервер в памяти (bufconn): весь стек —
// HTTP/2, сериализация, interceptors, метаданные — работает как в продакшене,
// только без TCP-порта.
func start(t *testing.T, model inference.Model) inferencev1.InferenceServiceClient {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	auth := inference.Auth{Keys: []string{testKey}}
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(inference.UnaryRecovery(log), inference.UnaryLogging(log), auth.Unary()),
		grpc.ChainStreamInterceptor(inference.StreamRecovery(log), inference.StreamLogging(log), auth.Stream()),
	)
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: model})

	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(inference.BearerToken{Token: testKey, Insecure: true}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return inferencev1.NewInferenceServiceClient(conn)
}

func TestComplete(t *testing.T) {
	c := start(t, inference.Echo{})
	resp, err := c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "привет из gRPC мир", MaxTokens: 3})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetText() != "привет из gRPC" {
		t.Errorf("text = %q", resp.GetText())
	}
	if u := resp.GetUsage(); u.GetPromptTokens() != 4 || u.GetCompletionTokens() != 3 {
		t.Errorf("usage = %v", u)
	}
	if resp.GetLatency() == nil {
		t.Error("latency не заполнено")
	}
}

func TestValidation(t *testing.T) {
	c := start(t, inference.Echo{})
	for _, req := range []*inferencev1.CompleteRequest{
		{Prompt: "  "},
		{Prompt: "ok", MaxTokens: -1},
	} {
		_, err := c.Complete(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("%v: code = %v, want InvalidArgument", req, status.Code(err))
		}
	}
}

func TestAuth(t *testing.T) {
	c := start(t, inference.Echo{})
	noKey := startNoKey(t)
	_, err := noKey.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"}); err != nil {
		t.Fatalf("с ключом: %v", err)
	}
}

func startNoKey(t *testing.T) inferencev1.InferenceServiceClient {
	t.Helper()
	srv := grpc.NewServer(grpc.UnaryInterceptor(inference.Auth{Keys: []string{testKey}}.Unary()))
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: inference.Echo{}})
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return inferencev1.NewInferenceServiceClient(conn)
}

func TestDeadline(t *testing.T) {
	c := start(t, inference.Echo{Delay: time.Second})
	// Дедлайн клиента уходит на сервер в заголовке grpc-timeout, и контекст
	// обработчика отменяется сам: модель прекращает генерацию.
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.Complete(ctx, &inferencev1.CompleteRequest{Prompt: "очень долгий ответ"})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("code = %v, want DeadlineExceeded", status.Code(err))
	}
	if d := time.Since(start); d > 900*time.Millisecond {
		t.Errorf("ответ через %v: сервер не прервал генерацию", d)
	}
}

func TestStreamComplete(t *testing.T) {
	c := start(t, inference.Echo{})
	stream, err := c.StreamComplete(t.Context(), &inferencev1.StreamCompleteRequest{Prompt: "раз два три"})
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	var usage *inferencev1.Usage
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch ev := msg.GetEvent().(type) {
		case *inferencev1.StreamCompleteResponse_Token:
			tokens = append(tokens, ev.Token)
		case *inferencev1.StreamCompleteResponse_Usage:
			usage = ev.Usage
		}
	}
	if len(tokens) != 3 || tokens[1] != " два" {
		t.Errorf("tokens = %q", tokens)
	}
	if usage.GetCompletionTokens() != 3 {
		t.Errorf("usage = %v", usage)
	}
}

func TestIndexDocuments(t *testing.T) {
	c := start(t, inference.Echo{})
	stream, err := c.IndexDocuments(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	long := make([]rune, 1200)
	for i := range long {
		long[i] = 'я'
	}
	for _, d := range []*inferencev1.IndexDocumentsRequest{
		{Source: "a.md", Text: "короткий"},
		{Source: "empty.md", Text: "   "},
		{Source: "b.md", Text: string(long)},
	} {
		if err := stream.Send(d); err != nil {
			t.Fatal(err)
		}
	}
	res, err := stream.CloseAndRecv()
	if err != nil {
		t.Fatal(err)
	}
	if res.GetDocuments() != 2 || res.GetChunks() != 4 || len(res.GetSkipped()) != 1 || res.GetSkipped()[0] != "empty.md" {
		t.Errorf("res = %v", res)
	}
}

func TestChat(t *testing.T) {
	c := start(t, inference.Echo{})
	stream, err := c.Chat(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"/ping", "как дела"} {
		if err := stream.Send(&inferencev1.ChatRequest{Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.CloseSend(); err != nil {
		t.Fatal(err)
	}
	var got []*inferencev1.ChatResponse
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, msg)
	}
	if len(got) != 2 ||
		got[0].GetRole() != inferencev1.ChatResponse_ROLE_SYSTEM || got[0].GetText() != "pong" ||
		got[1].GetRole() != inferencev1.ChatResponse_ROLE_ASSISTANT || got[1].GetText() != "как дела" {
		t.Errorf("got = %v", got)
	}
}

type panicModel struct{}

func (panicModel) Generate(context.Context, string, int) iter.Seq2[string, error] {
	panic("ошибка в модели")
}

func TestRecovery(t *testing.T) {
	c := start(t, panicModel{})
	_, err := c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"})
	if status.Code(err) != codes.Internal {
		t.Fatalf("code = %v, want Internal", status.Code(err))
	}
	// Сервер жив и отвечает дальше.
	_, err = c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"})
	if status.Code(err) != codes.Internal {
		t.Fatalf("второй вызов: %v", err)
	}
}

type failingModel struct{}

func (failingModel) Generate(context.Context, string, int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) { yield("", errors.New("connection refused")) }
}

func TestModelUnavailable(t *testing.T) {
	c := start(t, failingModel{})
	_, err := c.Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "x"})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

// flakyModel отказывает первые n вызовов.
type flakyModel struct{ fails *atomic.Int32 }

func (m flakyModel) Generate(ctx context.Context, p string, n int) iter.Seq2[string, error] {
	if m.fails.Add(-1) >= 0 {
		return failingModel{}.Generate(ctx, p, n)
	}
	return inference.Echo{}.Generate(ctx, p, n)
}

func TestClientRetryPolicy(t *testing.T) {
	var fails atomic.Int32
	fails.Store(2)
	srv := grpc.NewServer()
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: flakyModel{&fails}})
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(inference.RetryServiceConfig),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	resp, err := inferencev1.NewInferenceServiceClient(conn).Complete(t.Context(), &inferencev1.CompleteRequest{Prompt: "третья попытка"})
	if err != nil {
		t.Fatalf("клиент должен был повторить вызов: %v", err)
	}
	if resp.GetText() != "третья попытка" || fails.Load() != -1 {
		t.Errorf("text = %q, fails = %d", resp.GetText(), fails.Load())
	}
}
