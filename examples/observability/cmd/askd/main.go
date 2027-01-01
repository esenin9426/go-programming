// Команда askd — HTTP-сервис «вопрос по базе знаний», который вызывает
// inferd по gRPC. Логи, метрики и трейсы — из пакета obs.
//
//	INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd -trace stdout &
//	INFERENCE_API_KEY=dev-key go run ./examples/observability/cmd/askd -trace stdout
//	curl -s localhost:8080/v1/ask -d '{"question":"Что такое горутина?"}'
//	curl -s localhost:8080/metrics | grep -E '^(http|llm)_'
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
	"github.com/esenin9426/go-programming/examples/observability/ask"
	"github.com/esenin9426/go-programming/examples/observability/obs"
)

var version = "dev" // подставляется при сборке: -ldflags "-X main.version=v1.2.3"

func main() {
	addr := flag.String("addr", ":8080", "HTTP-адрес")
	target := flag.String("inference", "localhost:9090", "адрес inferd")
	traceKind := flag.String("trace", "none", "куда отправлять трейсы: none, stdout, otlp")
	flag.Parse()
	if err := run(*addr, *target, *traceKind); err != nil {
		slog.Error("askd", "err", err)
		os.Exit(1)
	}
}

func run(addr, target, traceKind string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := obs.NewLogger(os.Stdout, slog.LevelInfo)
	exp, err := obs.NewExporter(ctx, traceKind)
	if err != nil {
		return err
	}
	shutdownTracing, err := obs.SetupTracing(ctx, "askd", version, exp, 1)
	if err != nil {
		return err
	}
	defer func() {
		// Отдельный контекст: ctx уже отменён сигналом, а спаны нужно дослать.
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTracing(c)
	}()

	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(inference.BearerToken{Token: os.Getenv("INFERENCE_API_KEY"), Insecure: true}),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()), // спан на каждый вызов + traceparent в метаданных
		grpc.WithDisableServiceConfig(),                    // не ждать TXT-запись в DNS (модуль 10)
	)
	if err != nil {
		return err
	}
	defer conn.Close()

	svc := &ask.Service{
		Retriever: ask.Docs{
			"Горутина — лёгкий поток, которым управляет рантайм Go.",
			"Канал передаёт значения между горутинами.",
			"Контекст отменяет работу по цепочке вызовов.",
		},
		Model:     grpcModel{inferencev1.NewInferenceServiceClient(conn)},
		ModelName: "echo",
		LLM:       obs.NewLLMMetrics(reg),
		Log:       log,
	}
	mux := http.NewServeMux()
	svc.Register(mux)
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{EnableOpenMetrics: true})) // OpenMetrics нужен для exemplars

	// Снаружи — otelhttp: он создаёт серверный спан (или продолжает трейс
	// из заголовка traceparent), и метрики внутри уже видят trace_id.
	handler := otelhttp.NewHandler(obs.NewHTTPMetrics(reg).Wrap(mux), "askd",
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			_, route := mux.Handler(r)
			return route // "POST /v1/ask", а не путь с ID
		}),
		otelhttp.WithFilter(func(r *http.Request) bool { return r.URL.Path != "/metrics" && r.URL.Path != "/livez" }),
	)

	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	log.Info("askd слушает", "addr", addr, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type grpcModel struct {
	c inferencev1.InferenceServiceClient
}

func (m grpcModel) Complete(ctx context.Context, prompt string) (ask.Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	resp, err := m.c.Complete(ctx, &inferencev1.CompleteRequest{Prompt: prompt, MaxTokens: 64})
	if err != nil {
		return ask.Answer{}, err
	}
	return ask.Answer{
		Text:             resp.GetText(),
		PromptTokens:     int(resp.GetUsage().GetPromptTokens()),
		CompletionTokens: int(resp.GetUsage().GetCompletionTokens()),
	}, nil
}
