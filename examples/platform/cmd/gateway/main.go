// Команда gateway — HTTP-шлюз AI-платформы.
//
// Выпустить ключ (секрет печатается один раз, запись дописывается в keys.jsonl):
//
//	go run ./examples/platform/cmd/gateway keygen -id ann -team red -roles developer -rpm 60 >> keys.jsonl
//
// Запустить (рядом должен работать inferd из модуля 10):
//
//	KEYS_FILE=keys.jsonl INFERENCE_API_KEY=dev-key go run ./examples/platform/cmd/gateway
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
	"github.com/esenin9426/go-programming/examples/grpc/inference"
	"github.com/esenin9426/go-programming/examples/observability/obs"
	"github.com/esenin9426/go-programming/examples/platform/gateway"
	"github.com/esenin9426/go-programming/examples/platform/keys"
	"github.com/esenin9426/go-programming/examples/platform/ratelimit"
	"github.com/esenin9426/go-programming/examples/platform/usage"
	"github.com/esenin9426/go-programming/examples/security/authz"
)

var version = "dev"

// serviceConfig: вызовы распределяются по всем подам inferd (адрес —
// dns:/// headless-сервиса), а Complete повторяется при UNAVAILABLE.
const serviceConfig = `{
  "loadBalancingConfig": [{"round_robin": {}}],
  "methodConfig": [{
    "name": [{"service": "inference.v1.InferenceService", "method": "Complete"}],
    "retryPolicy": {
      "maxAttempts": 3, "initialBackoff": "0.2s", "maxBackoff": "2s",
      "backoffMultiplier": 2, "retryableStatusCodes": ["UNAVAILABLE"]
    }
  }]
}`

func main() {
	if len(os.Args) > 1 && os.Args[1] == "keygen" {
		keygen(os.Args[2:])
		return
	}
	if err := run(); err != nil {
		slog.Error("gateway", "err", err)
		os.Exit(1)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := obs.NewLogger(os.Stdout, slog.LevelInfo)

	store, err := keys.LoadFile(env("KEYS_FILE", "keys.jsonl"))
	if err != nil {
		return err
	}
	exp, err := obs.NewExporter(ctx, env("TRACE_EXPORTER", "none"))
	if err != nil {
		return err
	}
	shutdownTracing, err := obs.SetupTracing(ctx, "gateway", version, exp, 1)
	if err != nil {
		return err
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTracing(c)
	}()

	conn, err := grpc.NewClient(env("INFERENCE_ADDR", "localhost:9090"),
		grpc.WithTransportCredentials(insecure.NewCredentials()), // в кластере — mTLS от service mesh
		grpc.WithPerRPCCredentials(inference.BearerToken{Token: os.Getenv("INFERENCE_API_KEY"), Insecure: true}),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithDefaultServiceConfig(serviceConfig),
		// Не искать service config в DNS (TXT-запись _grpc_config.<имя>):
		// он у нас свой, а резолвер ждёт ответа на TXT-запрос, прежде чем
		// отдать адреса. Когда DNS отвечает медленно, первый вызов
		// задерживается на секунды (модуль 10, «gRPC в продакшене»).
		grpc.WithDisableServiceConfig(),
	)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.Connect() // начать подключение сразу, а не при первом запросе

	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	limiter := ratelimit.New(time.Now)
	go func() { // неактивные ведра — раз в 10 минут
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				limiter.Sweep(time.Hour)
			}
		}
	}()

	gw := &gateway.Server{
		Keys:      store,
		Limiter:   limiter,
		Usage:     usage.NewRecorder(),
		Inference: inferencev1.NewInferenceServiceClient(conn),
		Health:    healthpb.NewHealthClient(conn),
		Policy:    authz.Default,
		LLM:       obs.NewLLMMetrics(reg),
		Log:       log,
		Timeout:   2 * time.Minute,
	}
	mux := http.NewServeMux()
	gw.Register(mux)
	app := otelhttp.NewHandler(obs.NewHTTPMetrics(reg).Wrap(mux), "gateway",
		otelhttp.WithFilter(func(r *http.Request) bool { return !strings.HasSuffix(r.URL.Path, "z") }))

	// Метрики — на отдельном порту: его не публикуют наружу через Ingress.
	metrics := &http.Server{Addr: env("METRICS_ADDR", ":9102"), ReadHeaderTimeout: 5 * time.Second,
		Handler: promhttp.HandlerFor(reg, promhttp.HandlerOpts{EnableOpenMetrics: true})}
	srv := &http.Server{
		Addr:              env("ADDR", ":8080"),
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// WriteTimeout не задан: SSE-стрим длится, пока идёт генерация;
		// её ограничивает Server.Timeout.
	}
	go func() { _ = metrics.ListenAndServe() }()
	go func() {
		<-ctx.Done()
		log.Info("остановка")
		c, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		_ = srv.Shutdown(c) // дождаться активных стримов
		_ = metrics.Shutdown(c)
	}()
	log.Info("gateway слушает", "addr", srv.Addr, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func keygen(args []string) {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	id := fs.String("id", "", "идентификатор ключа")
	team := fs.String("team", "", "команда")
	roles := fs.String("roles", "developer", "роли через запятую: viewer, developer, admin")
	rpm := fs.Int("rpm", 60, "запросов в минуту")
	_ = fs.Parse(args)
	if *id == "" || *team == "" {
		fmt.Fprintln(os.Stderr, "нужны -id и -team")
		os.Exit(2)
	}
	secret, k := keys.Generate(*id, *team, strings.Split(*roles, ","), *rpm)
	fmt.Fprintln(os.Stderr, "Ключ (сохраните, больше он не будет показан):")
	fmt.Fprintln(os.Stderr, secret)
	_ = json.NewEncoder(os.Stdout).Encode(k) // запись для keys.jsonl
}
