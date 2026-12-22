---
title: gRPC в продакшене
description: Что нужно gRPC-сервису на Go в продакшене — interceptors для логов, аутентификации и паник, повторы через service config, проверка здоровья и reflection, ограничения размера, keepalive, балансировка в Kubernetes (почему ClusterIP не балансирует gRPC), TLS и mTLS, graceful shutdown, тесты через bufconn, gRPC против REST и Connect.
---

## Interceptors

Interceptor — middleware gRPC. Унарный оборачивает один вызов, потоковый — весь стрим. Interceptors сервиса курса:

@include examples/grpc/inference/interceptors.go

Подключаются цепочкой:

```go
srv := grpc.NewServer(
	grpc.ChainUnaryInterceptor(inference.UnaryRecovery(log), inference.UnaryLogging(log), auth.Unary()),
	grpc.ChainStreamInterceptor(inference.StreamRecovery(log), inference.StreamLogging(log), auth.Stream()),
)
```

Первый в списке — **внешний**: recovery ловит панику и в логировании, и в обработчике, а в логе есть даже вызовы, отклонённые проверкой ключа.

**Recovery обязателен.** В отличие от `net/http`, grpc-go не перехватывает паники обработчиков: мы проверили, что паника в модели без этого interceptor роняет весь процесс, со всеми идущими стримами других клиентов.

Не пишите всё сами: [go-grpc-middleware](https://github.com/grpc-ecosystem/go-grpc-middleware) содержит готовые interceptors для логов, recovery, ограничения частоты, проверки полей и повторов, а метрики и трейсы добавляет OpenTelemetry ([модуль 11](/observability/tracing/#grpc)).

## Повторы

grpc-go умеет повторять вызовы сам — по политике в **service config**:

@include examples/grpc/inference/client.go

```go
conn, err := grpc.NewClient(addr, grpc.WithDefaultServiceConfig(inference.RetryServiceConfig), ...)
```

Тест `TestClientRetryPolicy` проверяет это: модель отказывает дважды с `Unavailable`, а клиент получает ответ с третьей попытки и даже не замечает сбоя.

- Повторяйте только **идемпотентные** вызовы. `Complete` можно повторить, а «списать деньги» — нет.
- Повторяются только вызовы, которые ещё не получили от сервера ни заголовков, ни сообщений. Стрим, начавший отдавать токены, повторён не будет.
- Политику может присылать и резолвер имён (например, управляющая плоскость xDS) — тогда её меняют без пересборки клиентов.

### Ловушка: service config из DNS

Резолвер `dns:///` (он используется по умолчанию) ищет service config ещё и в TXT-записи `_grpc_config.<имя>` и **не отдаёт адреса, пока не получит ответ**. На машине автора курса этот TXT-запрос к DNS-серверу шёл 10 секунд и заканчивался «no such host». В итоге:

- `grpc.NewClient("localhost:19393")` — проверка здоровья не уложилась в 4 секунды (`DeadlineExceeded`), хотя сервер работал;
- тот же адрес с `grpc.WithDisableServiceConfig()` — ответ за 8 мс;
- `127.0.0.1:19393` и `passthrough:///localhost:19393` — 1–3 мс: для IP-адреса и для `passthrough` DNS не запрашивается.

Шлюз платформы из-за этого первые секунды после старта отвечал на `/readyz` кодом 503. Если service config задаётся в коде через `WithDefaultServiceConfig`, добавляйте `grpc.WithDisableServiceConfig()`: клиент будет использовать вашу конфигурацию и не станет ждать DNS.

## Здоровье, reflection, ограничения

```go
hs := health.NewServer()
healthpb.RegisterHealthServer(srv, hs) // grpc.health.v1.Health/Check
reflection.Register(srv)               // схема методов для grpcurl, buf curl, Postman
```

Kubernetes проверяет gRPC-сервисы встроенной пробой:

```yaml
readinessProbe:
  grpc:
    port: 9090
```

Reflection позволяет вызывать сервер, не имея `.proto`:

```bash
buf curl --protocol grpc --http2-prior-knowledge --list-methods http://localhost:9090
buf curl --protocol grpc --http2-prior-knowledge -H 'authorization: Bearer dev-key' \
  -d '{"prompt":"json тоже работает","max_tokens":2}' \
  http://localhost:9090/inference.v1.InferenceService/Complete
```

```json
{
  "text": "json тоже",
  "usage": { "promptTokens": 3, "completionTokens": 2 },
  "latency": "0.102419371s"
}
```

При первом запуске reflection курса не работала: interceptor ключей закрыл и её, и `buf curl` писал «failed to find service». Поэтому у `Auth` есть список открытых префиксов. Reflection раскрывает только схему, но во внешнем API её лучше закрыть.

Ограничения по умолчанию: входящее сообщение — **4 МБ** (`grpc.MaxRecvMsgSize`), исходящее не ограничено. Большие документы передавайте клиентским стримом частями, а не одним сообщением.

## Балансировка в Kubernetes

gRPC держит **одно долгое HTTP/2-соединение** и пускает по нему все вызовы. Обычный `Service` типа `ClusterIP` балансирует **соединения**, а не запросы. В итоге все вызовы клиента уходят в один под, даже если подов десять, а новые поды после масштабирования не получают нагрузки.

Решения:

1. **Балансировка на клиенте.** Headless Service (`clusterIP: None`) отдаёт в DNS адреса всех подов, а клиент сам распределяет вызовы:

   ```go
   grpc.NewClient("dns:///inference-headless.ai.svc.cluster.local:9090",
   	grpc.WithDefaultServiceConfig(`{"loadBalancingConfig":[{"round_robin":{}}]}`),
   	grpc.WithDisableServiceConfig()) // см. «Ловушка: service config из DNS» выше
   ```

   Мы проверили на двух серверах за адресом `localhost` (IPv4 и IPv6): по умолчанию (`pick_first`) все 10 вызовов ушли на один сервер, с `round_robin` — 6 и 4.

2. **`MaxConnectionAge` на сервере**: сервер периодически закрывает соединения, клиенты переподключаются и попадают на новые поды. Включено в `inferd`.
3. **Service mesh или L7-прокси** (Istio, Linkerd, Envoy) балансирует запросы сам и добавляет mTLS.

## TLS и mTLS

`insecure.NewCredentials()` — только для локальной разработки. В продакшене:

```go
// сервер
creds, err := credentials.NewServerTLSFromFile("server.crt", "server.key")
srv := grpc.NewServer(grpc.Creds(creds))

// клиент: системные корневые сертификаты
conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS13})))
```

**mTLS** — сертификат есть и у клиента, и сервер проверяет его (`tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pool}`). Это стандарт для связи сервисов внутри кластера: сервис инференса знает, что его вызывает именно шлюз. Выпуск и ротацию сертификатов обычно берёт на себя cert-manager или service mesh. Подробнее о TLS — в [модуле 4](/network/https/), об авторизации между сервисами — в [модуле 9](/security/authorization/#между-сервисами).

## Graceful shutdown

@include examples/grpc/cmd/inferd/main.go

- `hs.Shutdown()` переводит сервисы в `NOT_SERVING`, и балансировщик перестаёт слать новые вызовы.
- `GracefulStop` перестаёт принимать соединения и ждёт завершения идущих вызовов. Стрим генерации может длиться минуты, поэтому через 20 с — жёсткий `Stop`.
- В Kubernetes `terminationGracePeriodSeconds` должен быть больше этого времени ([модуль 13](/devops/shutdown-observability/)).

## Тесты: bufconn

Сервер тестируется **целиком** — с HTTP/2, сериализацией, interceptors и метаданными, — но без TCP-порта: `bufconn` даёт соединение в памяти.

```go
lis := bufconn.Listen(1 << 20)
go srv.Serve(lis)
t.Cleanup(srv.Stop)

conn, err := grpc.NewClient("passthrough:///bufnet",
	grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
	grpc.WithTransportCredentials(insecure.NewCredentials()),
)
```

Тесты курса проверяют все четыре вида RPC, проверку полей, ключ, дедлайн, повторы, восстановление после паники и недоступность модели. Полностью — в [практикуме](/grpc/practice/#сервер-инференса). Логику обработчика без gRPC можно тестировать и прямым вызовом метода `Server.Complete` с фейковой моделью.

## gRPC, REST или Connect

| | REST + JSON | gRPC | Connect |
|---|---|---|---|
| Контракт | OpenAPI (по желанию) | `.proto`, обязателен | `.proto` |
| Браузер | да | нет (нужен gRPC-Web и прокси) | да |
| Стриминг | SSE, WebSocket | 4 вида, встроен | как gRPC; в браузере — серверный |
| `curl` | да | `grpcurl`, `buf curl` | да, JSON по HTTP/1.1 |
| Где хорош | публичный API | связь сервисов внутри | когда нужно и то и другое |

Типичная AI-платформа: **gRPC внутри** (шлюз → инференс → поиск), **REST или OpenAI-совместимый HTTP снаружи** — клиенты привыкли к нему. Если нужен один контракт для обеих сторон: [Connect](https://connectrpc.com) (тот же `.proto`, сервер на обычном `net/http`) или [grpc-gateway](https://github.com/grpc-ecosystem/grpc-gateway) (REST-прокси по аннотациям в `.proto`).

## Проверьте себя

```quiz
? Что будет, если обработчик gRPC паникует, а recovery interceptor не подключён?
- клиент получит `Internal`, сервер продолжит работу
+ упадёт весь процесс сервера со всеми идущими вызовами
- grpc-go перезапустит обработчик
- клиент получит `Unknown`

? Почему Service типа ClusterIP в Kubernetes плохо балансирует gRPC?
+ он распределяет соединения, а gRPC пускает все вызовы по одному долгому HTTP/2-соединению
- gRPC не работает через kube-proxy
- ClusterIP не поддерживает HTTP/2
- он балансирует только UDP

? Какие вызовы можно отдавать на автоматический повтор?
+ идемпотентные: повтор не изменит результат
- любые, gRPC сам уберёт дубликаты
- только стримы
- только вызовы с `codes.Internal`

? В каком порядке выполняются interceptors из `grpc.ChainUnaryInterceptor(a, b, c)`?
+ `a` — внешний: вызывается первым и завершается последним
- `c` — внешний
- в случайном порядке
- параллельно

? Как протестировать gRPC-сервер со всеми interceptors без открытия порта?
+ `bufconn.Listen` и клиент с `grpc.WithContextDialer`
- только через `httptest.NewServer`
- никак, нужен Docker
- вызывать методы сервера напрямую — это то же самое
```
