---
title: Graceful shutdown и наблюдаемость
description: Обработка SIGTERM, порядок остановки, метрики Prometheus, трассировка OpenTelemetry, структурные логи.
---

## Graceful shutdown

Порядок корректной остановки сервиса:

1. Поймать `SIGTERM` (Kubernetes) или `SIGINT` (Ctrl+C) — `signal.NotifyContext`.
2. Перевести readiness в «не готов» и подождать несколько секунд.
3. `http.Server.Shutdown(ctx)`: закрыть листенеры, дождаться активных запросов (с таймаутом).
4. Остановить фоновые воркеры (отменить их контекст, дождаться `WaitGroup`), дописать батчи (`Batcher.Close()`).
5. Закрыть пулы соединений с БД.
6. Выйти до истечения `terminationGracePeriodSeconds` (по умолчанию 30 с), иначе придёт `SIGKILL`.

Реализация с тестом, который проверяет, что «запрос в полёте» успевает завершиться, — в [практикуме](/devops/practice/#graceful-shutdown). Собранный воедино пример — `examples/shortener/main.go` на [странице модуля](/devops/#сервис-готовый-к-kubernetes).

Для **стриминговых** ответов LLM, которые длятся минуты, `Shutdown` будет ждать их до таймаута. Варианты: увеличить grace period, или по сигналу корректно завершать стримы (отправить клиенту событие «переподключитесь»).

## Метрики: Prometheus

Здесь — минимум, который нужен сервису в Kubernetes. Подробно — метки и кардинальность, гистограммы для LLM, алерты, exemplars, трейс через HTTP и gRPC, логи с `trace_id` — в [модуле 11. Наблюдаемость](/observability/).

```go
import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Длительность HTTP-запросов",
		Buckets: prometheus.DefBuckets,
	}, []string{"route", "code"})

	llmTokens = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "llm_tokens_total",
		Help: "Потраченные токены LLM",
	}, []string{"model", "direction"})
)

mux.Handle("GET /metrics", promhttp.Handler())

// в коде:
llmTokens.WithLabelValues("qwen3.5:2b", "output").Add(float64(usage.OutputTokens))
```

Правило меток: только значения с **ограниченным** числом вариантов (маршрут-шаблон, а не URL с id; модель, а не id пользователя), иначе Prometheus «взорвётся» по памяти.

Метрики Go-рантайма (горутины, GC, память) клиент Prometheus экспортирует автоматически — первое, на что смотреть при утечках.

## Трассировка: OpenTelemetry

Распределённый трейс показывает путь запроса через сервисы: HTTP → поиск в pgvector → вызов LLM → запись в ClickHouse, и сколько занял каждый шаг.

```go
tracer := otel.Tracer("rag")

func (s *Service) Answer(ctx context.Context, q string) (string, error) {
	ctx, span := tracer.Start(ctx, "rag.answer")
	defer span.End()

	docs, err := s.search(ctx, q) // дочерний span внутри
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}
	span.SetAttributes(attribute.Int("rag.docs", len(docs)))
	return s.llm.Complete(ctx, buildPrompt(q, docs))
}
```

HTTP-сервер и клиент инструментируются обёртками `otelhttp.NewHandler` и `otelhttp.NewTransport`; pgx — через `pgx.ConnConfig.Tracer` (пакет `otelpgx`). Контекст трейса передаётся через `ctx` — ещё одна причина протаскивать его везде. Запросы к модели (Ollama, vLLM, облако) — это обычный HTTP, поэтому `otelhttp.NewTransport` в `http.Client` LLM-клиента сразу даёт трейсы вызовов модели.

## Логи

JSON-логи через `slog` (см. [урок](/libraries/json-slog-config/#logslog--структурные-логи)) с `trace_id` и `request_id` в каждой записи — тогда по одному id находятся и логи, и трейс. Не логируйте секреты, полные промпты с персональными данными и ответы моделей целиком без необходимости.

## Проверьте себя

```quiz
? Что делает `srv.Shutdown(ctx)`?
+ перестаёт принимать новые соединения и ждёт завершения текущих запросов до истечения `ctx`
- сразу закрывает все соединения
- перезапускает сервер
- ничего, если не вызвать `os.Exit`

? Каким сигналом Kubernetes просит под завершиться?
- SIGKILL
+ SIGTERM, а через `terminationGracePeriodSeconds` — SIGKILL
- SIGINT
- SIGHUP

? Чем трассировка (OpenTelemetry) дополняет метрики и логи?
+ показывает путь одного запроса через все сервисы и время каждого шага
- заменяет логи полностью
- считает загрузку CPU
- нужна только для баз данных
```
