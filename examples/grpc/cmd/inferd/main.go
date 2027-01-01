// Команда inferd — gRPC-сервер инференса.
//
//	INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd             # модель-эхо
//	INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd -model llm  # Qwen через Ollama
//	grpcurl -plaintext localhost:9090 list                                    # работает reflection
package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	"github.com/esenin9426/go-programming/examples/ai/llm"
	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
	"github.com/esenin9426/go-programming/examples/observability/obs"
)

func main() {
	addr := flag.String("addr", ":9090", "адрес")
	modelName := flag.String("model", "echo", "echo или llm (OpenAI-совместимый API из LLM_BASE_URL)")
	traceKind := flag.String("trace", "none", "куда отправлять трейсы: none, stdout, otlp (модуль 11)")
	flag.Parse()
	log := obs.NewLogger(os.Stderr, slog.LevelInfo)

	exp, err := obs.NewExporter(context.Background(), *traceKind)
	if err != nil {
		log.Error("трейсинг", "err", err)
		os.Exit(1)
	}
	shutdownTracing, err := obs.SetupTracing(context.Background(), "inferd", "dev", exp, 1)
	if err != nil {
		log.Error("трейсинг", "err", err)
		os.Exit(1)
	}
	defer shutdownTracing(context.Background()) //nolint:errcheck // при выходе ошибку некуда вернуть

	keys := strings.Split(os.Getenv("INFERENCE_API_KEYS"), ",")
	if keys[0] == "" {
		log.Error("задайте INFERENCE_API_KEYS")
		os.Exit(1)
	}
	var model inference.Model = inference.Echo{Delay: 50 * time.Millisecond}
	if *modelName == "llm" {
		model = inference.LLM{Client: llm.FromEnv(), System: "Отвечай на языке вопроса, кратко."}
	}

	// Reflection открыта без ключа: она раскрывает только схему API.
	// Во внешнем API её лучше выключить или закрыть ключом.
	auth := inference.Auth{Keys: keys, Public: []string{"/grpc.reflection."}}
	srv := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()), // спан на вызов, продолжает трейс клиента
		grpc.ChainUnaryInterceptor(inference.UnaryRecovery(log), inference.UnaryLogging(log), auth.Unary()),
		grpc.ChainStreamInterceptor(inference.StreamRecovery(log), inference.StreamLogging(log), auth.Stream()),
		grpc.MaxRecvMsgSize(8<<20), // по умолчанию 4 МБ
		// Закрывать простаивающие соединения, чтобы клиенты переподключались
		// и нагрузка перераспределялась по новым подам.
		grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionAge: 5 * time.Minute, MaxConnectionAgeGrace: time.Minute}),
	)
	inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: model})

	hs := health.NewServer() // стандартная проверка здоровья: ей пользуются Kubernetes и балансировщики
	healthpb.RegisterHealthServer(srv, hs)
	reflection.Register(srv) // grpcurl и Postman узнают методы без .proto

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		hs.Shutdown() // все сервисы NOT_SERVING: балансировщик перестаёт слать запросы
		done := make(chan struct{})
		go func() { srv.GracefulStop(); close(done) }() // дождаться идущих вызовов и стримов
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			srv.Stop() // стримы могут жить долго — не ждём бесконечно
		}
	}()
	log.Info("inferd слушает", "addr", lis.Addr().String(), "model", *modelName)
	if err := srv.Serve(lis); err != nil {
		log.Error("serve", "err", err)
	}
}
