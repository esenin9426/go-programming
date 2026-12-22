---
title: Трейсинг
description: Распределённый трейсинг на Go с OpenTelemetry — трейс, спан и контекст, заголовок W3C traceparent, настройка SDK и экспортёры OTLP, otelhttp для HTTP-сервера и клиента, otelgrpc для gRPC, свои спаны с атрибутами и ошибками, соглашения gen_ai для LLM, сэмплирование, Jaeger, тесты через tracetest.
---

## Зачем трейсы

Метрика говорит: «95-й перцентиль `/v1/ask` вырос до 8 секунд». Лог говорит: «запрос abc обработан за 8 секунд». Ни то ни другое не говорит, **где** ушли эти 8 секунд: в поиске, в очереди к модели, в самой генерации или в повторе после ошибки. Трейс показывает именно это — дерево операций одного запроса с временем каждой, через все сервисы.

```text
POST /v1/ask                              askd     ████████████████████████  461 мс
├─ retrieve                               askd     █                           0,1 мс
└─ chat echo                              askd      ███████████████████████  460 мс
   └─ inference.v1.InferenceService/Complete  askd → inferd (клиентский спан)
      └─ inference.v1.InferenceService/Complete     inferd (серверный спан)
```

## Понятия

- **Трейс** — путь одного запроса, у него 16-байтный `trace_id`.
- **Спан** — одна операция в трейсе: имя, начало, длительность, атрибуты, статус, события. У каждого 8-байтный `span_id` и ссылка на родителя.
- **Контекст спана** живёт в `context.Context`. Новый спан, начатый от `ctx`, становится дочерним. Поэтому трейсинг в Go работает, только если `ctx` честно передаётся по всей цепочке вызовов — ещё одна причина делать это всегда.
- **Распространение (propagation)** — передача контекста между процессами. Стандарт — заголовок [W3C `traceparent`](https://www.w3.org/TR/trace-context/):

  ```text
  traceparent: 00-7fbdb3beba0305dfec03e8f0d910af74-f19da356ef3f88ec-01
  ```

  версия, `trace_id`, `span_id` родителя, флаги (01 — записывается). Разобрать его самому — [упражнение модуля](/observability/practice/#упражнения).

## OpenTelemetry

[OpenTelemetry](https://opentelemetry.io) (OTel) — стандарт и набор библиотек для трейсов, метрик и логов. Код инструментируется один раз через API OTel, а куда отправлять данные (Jaeger, Tempo, Datadog, Honeycomb), решает настройка SDK. Привязки к поставщику нет.

Настройка в курсе:

@include examples/observability/obs/tracing.go

- **`WithBatcher`** — спаны копятся и уходят пачками в фоне. Синхронный экспорт (`WithSyncer`) годится только для отладки: он замедляет каждый запрос.
- **`Shutdown` при остановке** — иначе последние спаны в буфере потеряются. В `askd` он вызывается в `defer` с отдельным контекстом, потому что основной уже отменён сигналом.
- **Ресурс** — атрибуты процесса: `service.name`, `service.version`. По ним в Jaeger выбирают сервис.
- **OTLP-экспортёр** настраивается стандартными переменными окружения: `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS`. Код не меняется при переезде с Jaeger на облачный сервис.

Версия пакета `semconv` должна совпадать с той, что использует SDK (`resource.Default()`), иначе `resource.Merge` вернёт ошибку о конфликте Schema URL. В OTel v1.48 это `semconv/v1.45.0`.

## HTTP: otelhttp

```go
handler := otelhttp.NewHandler(metrics.Wrap(mux), "askd",
	otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
		_, route := mux.Handler(r)
		return route // "POST /v1/ask"
	}),
	otelhttp.WithFilter(func(r *http.Request) bool { return r.URL.Path != "/metrics" }),
)

client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
```

- **Сервер** (`NewHandler`) читает `traceparent` из запроса и продолжает трейс, а если заголовка нет — начинает новый.
- **Клиент** (`NewTransport`) создаёт клиентский спан и записывает `traceparent` в исходящий запрос. Запрос должен быть создан с контекстом: `http.NewRequestWithContext(ctx, ...)`.
- Имя спана — шаблон маршрута, а не путь: по той же причине, что и метки метрик.
- `otelhttp` снаружи метрик: тогда middleware метрик видит спан и пишет exemplar.

Тест `TestPropagation` поднимает два сервера: фронт вызывает бэкенд через инструментированный клиент. Он проверяет, что все три спана — сервер фронта, клиентский вызов, сервер бэкенда — в одном трейсе, и что бэкенд получил `traceparent` с этим `trace_id`.

## gRPC

В gRPC трейсинг подключается не interceptor, а **stats handler**:

```go
// сервер
grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler()), ...)

// клиент
grpc.NewClient(addr, grpc.WithStatsHandler(otelgrpc.NewClientHandler()), ...)
```

Контекст передаётся в метаданных вызова тем же форматом `traceparent`. В живом запуске курса `askd` и `inferd` писали спаны в разные потоки вывода, но `trace_id` был один: `7fbdb3be…af74` в 9 записях `askd` и 2 записях `inferd`. У серверного спана `inferd` родитель помечен `"Remote":true` — он пришёл из другого процесса. Строка лога gRPC-вызова в `inferd` тоже получила этот `trace_id`, потому что interceptor логирования пишет с контекстом вызова.

## Свои спаны

Автоматическая инструментация даёт спаны на границах: HTTP и gRPC. Внутренние этапы — поиск, сборка промпта, вызов модели — размечаются вручную:

```go
func (s *Service) complete(ctx context.Context, p string) (Answer, error) {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "chat "+s.ModelName,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("gen_ai.operation.name", "chat"),
			attribute.String("gen_ai.request.model", s.ModelName),
		))
	defer span.End()

	ans, err := s.Model.Complete(ctx, p) // ctx со спаном — дочерние спаны gRPC встанут под него
	if err != nil {
		span.RecordError(err)              // событие exception с текстом ошибки
		span.SetStatus(codes.Error, "llm failed")
		return Answer{}, err
	}
	span.SetAttributes(
		attribute.Int("gen_ai.usage.input_tokens", ans.PromptTokens),
		attribute.Int("gen_ai.usage.output_tokens", ans.CompletionTokens),
	)
	return ans, nil
}
```

- **`defer span.End()`** сразу после `Start`. Незакрытый спан не будет отправлен.
- **Передавайте дальше новый `ctx`**, а не исходный. Иначе вложенные спаны станут соседями.
- **Ошибку** записывайте и событием (`RecordError`), и статусом (`SetStatus`). Только статус делает спан «красным» в Jaeger.
- **Атрибуты** — по [семантическим соглашениям](https://opentelemetry.io/docs/specs/semconv/): `http.*`, `db.*`, `rpc.*`, для моделей — `gen_ai.*`. Тогда готовые дашборды понимают ваши спаны. В атрибутах, в отличие от меток метрик, высокая кардинальность допустима: ID пользователя или документа — можно. Тексты промптов — осторожно: они большие и могут содержать персональные данные.
- **Имя трейсера** — путь импорта пакета.

## Сэмплирование

Хранить каждый трейс дорого. `TraceIDRatioBased(0.1)` сохраняет 10 % трейсов, а `ParentBased` гарантирует, что решение первого сервиса соблюдают все остальные. Иначе каждый сервис бросал бы свою монетку, и трейсы получались бы с дырами.

Сэмплирование «в голове» трейса не знает, будет ли запрос медленным или ошибочным. Чтобы сохранять **все** ошибки и медленные запросы и только часть быстрых, используют tail sampling в [OpenTelemetry Collector](https://opentelemetry.io/docs/collector/): он видит трейс целиком и решает после.

## Jaeger

```bash
docker compose -f deploy/observability/compose.yaml up -d
INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd -trace otlp &
INFERENCE_API_KEY=dev-key go run ./examples/observability/cmd/askd -trace otlp &
curl -s localhost:8080/v1/ask -d '{"question":"Что такое горутина?"}'
open http://localhost:16686   # сервис askd → Find Traces
```

@include deploy/observability/compose.yaml yaml

Без Docker тот же трейс можно увидеть флагом `-trace stdout`: спаны печатаются в stderr в JSON.

## Тесты

`tracetest.NewSpanRecorder` собирает завершённые спаны в памяти:

```go
rec := tracetest.NewSpanRecorder()
tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
otel.SetTracerProvider(tp) // или передать tp в WithTracerProvider
// ... вызов ...
for _, s := range rec.Ended() {
	t.Log(s.Name(), s.Status().Code, s.Attributes(), s.Events())
}
```

Глобальный провайдер — общее состояние: тесты, которые его меняют, не запускайте с `t.Parallel()`. Лучше передавать провайдер явно, как в `TestPropagation`.

## Проверьте себя

```quiz
? Как контекст трейса передаётся от askd к inferd по gRPC?
+ в метаданных вызова в формате W3C `traceparent`; его пишет клиентский и читает серверный stats handler otelgrpc
- через общую базу данных
- inferd сам ищет трейс по времени запроса
- в теле Protobuf-сообщения

? Вложенный вызов модели оказался соседним спаном, а не дочерним. Почему?
+ в вызов передали исходный `ctx`, а не контекст, который вернул `tracer.Start`
- забыли `span.End()`
- сэмплирование отбросило родителя
- у спанов разные имена

? Зачем `ParentBased` в сэмплере?
+ чтобы все сервисы следовали решению первого и трейсы не были с дырами
- чтобы сохранять только корневые спаны
- чтобы родительский спан всегда сохранялся, а дочерние — нет
- он ускоряет экспорт

? Почему спаны отправляют `WithBatcher`, а не синхронно?
+ экспорт идёт пачками в фоне и не замедляет каждый запрос
- синхронный экспорт не поддерживает OTLP
- батчер сжимает трейсы
- так требует Jaeger

? Что нужно сделать, чтобы спан с ошибкой стал красным в Jaeger?
- только `span.RecordError(err)`
+ вызвать `span.SetStatus(codes.Error, ...)`, а `RecordError` добавить для текста ошибки
- вернуть ошибку из функции
- добавить атрибут `error=true`

? Можно ли положить ID пользователя в атрибут спана?
+ да, атрибуты спанов не создают временных рядов, высокая кардинальность допустима
- нет, это взорвёт кардинальность, как в метриках
- только в виде хэша
- только в корневом спане
```
