---
title: Сервисы gRPC
description: Сервис gRPC на Go — генерация кода, сервер и встраивание Unimplemented, четыре вида RPC (унарный, серверный, клиентский и двунаправленный стриминг), клиент и grpc.NewClient, коды ошибок и как их выбирать, дедлайны и отмена через context, метаданные, заголовки и трейлеры.
---

## Как устроен вызов

gRPC работает поверх **HTTP/2**. Каждый вызов — отдельный поток (stream) внутри одного TCP-соединения: сотни одновременных вызовов не открывают сотни соединений. Запрос — это `POST /inference.v1.InferenceService/Complete` с заголовками (метаданными), затем Protobuf-сообщения [в кадрах по 5 байтов заголовка](/grpc/practice/#упражнения) (упражнение `grpc/frame`), затем трейлеры со статусом. Поэтому статус ошибки приходит **в конце**, после всех сообщений стрима.

Из `.proto` генерируются два файла:

- `inference.pb.go` — типы сообщений (`protoc-gen-go`);
- `inference_grpc.pb.go` — интерфейс сервера `InferenceServiceServer`, функция регистрации и клиент `InferenceServiceClient` (`protoc-gen-go-grpc`).

## Сервер

Сервер — структура, реализующая сгенерированный интерфейс:

```go
type Server struct {
	inferencev1.UnimplementedInferenceServiceServer
	Model Model
}
```

Встраивание `Unimplemented...Server` **по значению** обязательно: когда в `.proto` появится новый метод, старый сервер продолжит компилироваться и на новый метод ответит `codes.Unimplemented`. Сгенерированный код проверяет это при регистрации.

```go
srv := grpc.NewServer()
inferencev1.RegisterInferenceServiceServer(srv, &inference.Server{Model: inference.Echo{}})
lis, _ := net.Listen("tcp", ":9090")
srv.Serve(lis)
```

Каждый вызов обрабатывается в своей горутине — как в `net/http`. Общие данные сервера защищайте мьютексом.

## Четыре вида RPC

| Вид | В `.proto` | Когда |
|---|---|---|
| Унарный | `rpc Complete(Req) returns (Resp)` | обычный запрос-ответ |
| Серверный стриминг | `returns (stream Resp)` | токены LLM, длинные выборки, подписка на события |
| Клиентский стриминг | `rpc X(stream Req)` | загрузка документов, телеметрия батчами |
| Двунаправленный | `rpc X(stream Req) returns (stream Resp)` | чат, голос, совместное редактирование |

### Унарный

Обычная функция: контекст и запрос на входе, ответ или ошибка на выходе.

```go
func (s *Server) Complete(ctx context.Context, req *inferencev1.CompleteRequest) (*inferencev1.CompleteResponse, error) {
	maxTokens, err := validate(req.GetPrompt(), req.GetMaxTokens())
	if err != nil {
		return nil, err
	}
	for tok, err := range s.Model.Generate(ctx, req.GetPrompt(), maxTokens) { ... }
}
```

### Серверный стриминг

Обработчик получает запрос и объект стрима, вызывает `Send` сколько нужно и возвращает `nil` — это конец стрима.

```go
func (s *Server) StreamComplete(req *inferencev1.StreamCompleteRequest, stream inferencev1.InferenceService_StreamCompleteServer) error {
	for tok, err := range s.Model.Generate(stream.Context(), req.GetPrompt(), maxTokens) {
		if err != nil {
			return toStatus(err)
		}
		if err := stream.Send(&inferencev1.StreamCompleteResponse{
			Event: &inferencev1.StreamCompleteResponse_Token{Token: tok},
		}); err != nil {
			return err // клиент ушёл
		}
	}
	...
}
```

`Send` блокируется, если клиент не успевает читать: HTTP/2 управляет потоком, и быстрая модель не забьёт память сервера токенами для медленного клиента. Контекст стрима отменяется, когда клиент отключился, — модель перестаёт генерировать, и токены не тратятся впустую.

### Клиентский стриминг

Читать до `io.EOF`, затем один раз `SendAndClose`:

```go
for {
	doc, err := stream.Recv()
	if errors.Is(err, io.EOF) {
		return stream.SendAndClose(res)
	}
	if err != nil {
		return err
	}
	...
}
```

### Двунаправленный

Обе стороны пишут и читают независимо. На сервере обычно хватает цикла «прочитал — ответил». Клиенту нужны две горутины: одна отправляет, другая читает. `CloseSend` сообщает серверу, что клиент больше ничего не пришлёт, и сервер получает `io.EOF`.

Полный сервер — в [практикуме](/grpc/practice/#сервер-инференса).

## Клиент

```go
conn, err := grpc.NewClient("localhost:9090",
	grpc.WithTransportCredentials(insecure.NewCredentials()), // без TLS — только локально
)
if err != nil {
	return err
}
defer conn.Close()
c := inferencev1.NewInferenceServiceClient(conn)
resp, err := c.Complete(ctx, &inferencev1.CompleteRequest{Prompt: "привет"})
```

- `grpc.NewClient` **не подключается** сразу: соединение устанавливается при первом вызове, а потом восстанавливается само. Старые `grpc.Dial` и `grpc.WithBlock` устарели.
- `*grpc.ClientConn` безопасен для горутин и рассчитан на всё время жизни программы. Создавайте **один** на адрес и передавайте как зависимость — не открывайте соединение на каждый запрос.
- Адрес — это URI: `dns:///inference.svc:9090` (по умолчанию), `unix:///tmp/inferd.sock`, `passthrough:///...` для тестов.

Чтение серверного стрима на клиенте:

```go
stream, err := c.StreamComplete(ctx, req)
if err != nil {
	return err
}
for {
	msg, err := stream.Recv()
	if errors.Is(err, io.EOF) {
		break // сервер закончил стрим успешно
	}
	if err != nil {
		return err // статус ошибки сервера
	}
	...
}
```

Ошибка стрима приходит из `Recv`, а не из вызова, который создал стрим: мы проверили, что `StreamComplete` у сервера без этого метода возвращает `nil`, а `Unimplemented` появляется только при первом `Recv`.

Клиентский код целиком — `examples/grpc/cmd/infer/main.go`.

## Коды ошибок

Ошибка gRPC — это **статус**: код из фиксированного списка и сообщение. Обработчик возвращает её через `status.Error`:

```go
return nil, status.Error(codes.InvalidArgument, "prompt is required")
```

Если вернуть обычную `error`, клиент получит `codes.Unknown`, а текст ошибки уйдёт клиенту — включая детали, которые ему видеть не нужно.

Код выбирают по тому, **что должен сделать клиент**:

| Код | Значит | Клиенту |
|---|---|---|
| `InvalidArgument` | запрос неверный при любом состоянии системы | исправить запрос, повторять бессмысленно |
| `NotFound` | ресурса нет | не повторять |
| `AlreadyExists` | создание дубликата | не повторять |
| `FailedPrecondition` | система не в том состоянии (документ ещё индексируется) | повторить после изменения состояния |
| `PermissionDenied` | нет прав | не повторять |
| `Unauthenticated` | нет или неверный ключ, токен | получить новый токен |
| `ResourceExhausted` | превышен лимит, квота, размер | подождать, уменьшить запрос |
| `Unavailable` | временно недоступен (перегрузка, перезапуск) | **повторить** с задержкой |
| `DeadlineExceeded` | не успели к дедлайну | повторить, если операция идемпотентна |
| `Canceled` | клиент отменил | — |
| `Unimplemented` | метода нет | обновить сервер или клиент |
| `Internal` | ошибка, которой быть не должно (паника, нарушен инвариант) | сообщить; повторять обычно бесполезно |

В сервере курса эту работу делает `toStatus`: ошибки контекста становятся `Canceled` и `DeadlineExceeded` (через `status.FromContextError`), остальные ошибки модели — `Unavailable`.

На клиенте:

```go
resp, err := c.Complete(ctx, req)
switch status.Code(err) {
case codes.OK:
case codes.InvalidArgument:
	return fmt.Errorf("неверный запрос: %s", status.Convert(err).Message())
case codes.Unavailable, codes.ResourceExhausted:
	// повторить позже
}
```

Для подробностей (какое поле неверно, через сколько повторить) есть `status.WithDetails` и сообщения из `google.golang.org/genproto/googleapis/rpc/errdetails`: `BadRequest`, `RetryInfo`, `QuotaFailure`.

## Дедлайны и отмена

Дедлайн задаётся контекстом клиента и **передаётся серверу** в заголовке `grpc-timeout`:

```go
ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
defer cancel()
resp, err := c.Complete(ctx, req) // через 2 с: codes.DeadlineExceeded
```

На сервере контекст обработчика отменяется сам, когда истекает дедлайн или клиент разрывает соединение. Если сервер передаёт этот же `ctx` дальше — в модель, в базу, в другой gRPC-сервис, — то отмена проходит по всей цепочке, и дедлайн уменьшается на каждом шаге. Тест `TestDeadline` проверяет это: модель с задержкой в секунду на токен, дедлайн клиента 50 мс, ответ `DeadlineExceeded` — и сервер прекращает генерацию, не дожидаясь секунды.

Наблюдение из запуска курса: клиент с таймаутом 120 мс получил `DeadlineExceeded`, а сервер записал в лог `Canceled`. Клиент разорвал поток по своему таймеру раньше, чем сработал таймер сервера. Это нормально, учитывайте при чтении логов.

**Всегда задавайте дедлайн.** Без него зависший сервер навсегда держит горутину, соединение и память клиента. Разумный дедлайн для внутреннего унарного вызова — секунды, для генерации LLM — минуты.

## Метаданные

Метаданные — HTTP/2-заголовки вызова: ключ API, ID запроса, версия клиента. Ключи — строки в нижнем регистре, значения — списки строк. Ключи с суффиксом `-bin` хранят двоичные значения.

```go
// клиент: добавить в исходящий контекст
ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", id)

// сервер: прочитать
md, _ := metadata.FromIncomingContext(ctx)
ids := md.Get("x-request-id") // []string

// сервер: отправить заголовок ответа и трейлер
grpc.SetHeader(ctx, metadata.Pairs("x-model", "qwen2.5:7b"))
grpc.SetTrailer(ctx, metadata.Pairs("x-tokens", "42"))

// клиент: получить их
var header, trailer metadata.MD
resp, err := c.Complete(ctx, req, grpc.Header(&header), grpc.Trailer(&trailer))
```

Ключ API, который нужно отправлять с каждым вызовом, удобнее передать через `grpc.WithPerRPCCredentials` — реализацию `credentials.PerRPCCredentials` (в курсе — `inference.BearerToken`). Такие учётные данные по умолчанию требуют TLS, чтобы ключ не ушёл в открытом виде.

## Проверьте себя

```quiz
? Зачем серверу встраивать `UnimplementedInferenceServiceServer`?
+ чтобы сервер компилировался после добавления методов в `.proto` и отвечал на новые методы `Unimplemented`
- это ускоряет сериализацию
- без него не работает стриминг
- чтобы автоматически генерировать документацию

? Обработчик вернул `errors.New("db down")`. Что получит клиент?
+ код `Unknown` и текст ошибки
- код `Unavailable`
- код `Internal` без текста
- соединение оборвётся

? Модель временно перегружена. Какой код вернуть, чтобы клиент повторил запрос?
- `Internal`
+ `Unavailable`
- `InvalidArgument`
- `FailedPrecondition`

? Как сервер узнаёт о дедлайне клиента?
+ дедлайн передаётся в заголовке `grpc-timeout`, и контекст обработчика отменяется сам
- никак, сервер работает до конца
- клиент отправляет отдельное сообщение отмены по таймеру сервера
- через метаданные, которые нужно прочитать вручную

? Сколько `*grpc.ClientConn` создавать для одного сервиса?
+ один на всё время жизни программы, он безопасен для горутин и сам переподключается
- новый на каждый вызов
- по одному на горутину
- по одному на каждый метод сервиса

? Как клиенту двунаправленного стрима сообщить серверу, что он больше ничего не отправит?
- закрыть `ClientConn`
+ вызвать `CloseSend`, сервер получит `io.EOF`
- отменить контекст
- отправить пустое сообщение
```
