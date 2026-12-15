---
title: 11. Наблюдаемость
description: Наблюдаемость Go-сервисов — структурные логи slog со связью с трейсами и скрытием секретов, метрики Prometheus (RED, гистограммы, кардинальность, exemplars, алерты), распределённый трейсинг OpenTelemetry через HTTP и gRPC, метрики LLM.
---

# Модуль 11. Наблюдаемость

Сервис в продакшене — чёрный ящик, пока он не рассказывает о себе. Пользователь пишет «ответ шёл минуту», и нужно понять: это поиск, модель, база или сеть? У одного пользователя или у всех? С какого момента? Наблюдаемость (observability) — это свойство системы отвечать на такие вопросы без новой выкладки с отладочным кодом.

Три источника данных, которые дополняют друг друга:

| | Отвечают на вопрос | Инструмент в Go | Хранилище |
|---|---|---|---|
| **Логи** | что именно произошло с этим запросом | `log/slog` | Loki, Elasticsearch, ClickHouse |
| **Метрики** | сколько, как часто, насколько быстро — в целом | `prometheus/client_golang` | Prometheus, VictoriaMetrics |
| **Трейсы** | где по пути через сервисы ушло время | OpenTelemetry | Jaeger, Tempo |

Сила — в связях между ними. В курсе каждая строка лога внутри запроса содержит `trace_id`, а точки гистограммы задержек ссылаются на конкретные трейсы (exemplars). Путь такой: алерт по метрике → медленный запрос на графике → его трейс → логи этого трейса.

Сквозной пример — HTTP-сервис `askd` (вопрос по базе знаний), который вызывает по gRPC сервис инференса из [модуля 10](/grpc/). Один запрос даёт один трейс через оба процесса.

| Урок | Темы |
|---|---|
| [Логи](/observability/logging/) | slog в продакшене, связь с трейсами, скрытие секретов, уровни на лету, что и сколько логировать |
| [Метрики](/observability/metrics/) | модель Prometheus, типы метрик, RED, кардинальность, гистограммы и квантили, exemplars, PromQL, алерты, метрики LLM, тесты |
| [Трейсинг](/observability/tracing/) | спаны и контекст, W3C traceparent, OpenTelemetry SDK, otelhttp и otelgrpc, свои спаны, сэмплирование, Jaeger, тесты |
| [Практикум](/observability/practice/) | LeetCode 295 и 359, подавление повторов в логах, `histogram_quantile`, заголовок `traceparent` |

## Запустить пример

```bash
INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd -trace stdout &
INFERENCE_API_KEY=dev-key go run ./examples/observability/cmd/askd -trace stdout &
curl -s localhost:8080/v1/ask -d '{"question":"Что такое горутина?"}'
curl -s localhost:8080/metrics | grep -E '^(http|llm)_'
```

С Jaeger и Prometheus (нужен Docker):

```bash
docker compose -f deploy/observability/compose.yaml up -d
# сервисы — с -trace otlp; Jaeger: http://localhost:16686, Prometheus: http://localhost:9091
```

## Упражнения модуля

@exercise observability/histquantile

@exercise observability/traceparent
