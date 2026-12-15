---
title: gRPC и Protobuf
description: Контракт на Protobuf, генерация кода, сервер и клиент gRPC, стриминг, interceptors.
---

gRPC — RPC-фреймворк поверх HTTP/2 с контрактом в Protobuf. Типичен для связи микросервисов внутри кластера: строгая схема, бинарный формат, стриминг в обе стороны. Многие AI-сервисы (например, серверы инференса) предоставляют gRPC API.

Здесь — первое знакомство. Подробно, с эволюцией схем, buf, ошибками, дедлайнами, повторами и балансировкой в Kubernetes, gRPC разобран в [модуле 10](/grpc/).

## Контракт

```protobuf
// proto/llm/v1/llm.proto
syntax = "proto3";
package llm.v1;
option go_package = "github.com/kortony/aiplatform/gen/llm/v1;llmv1";

service Completion {
  rpc Complete(CompleteRequest) returns (CompleteResponse);
  rpc Stream(CompleteRequest) returns (stream Token); // серверный стриминг
}

message CompleteRequest {
  string model = 1;
  string prompt = 2;
  int32 max_tokens = 3;
}
message CompleteResponse { string text = 1; int32 output_tokens = 2; }
message Token { string text = 1; }
```

## Генерация

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
# удобнее через buf: buf generate
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/llm/v1/llm.proto
```

> **В VS Code** поставьте расширение **Buf** (`bufbuild.vscode-buf`): подсветка `.proto`, проверка `buf lint` и форматирование при сохранении. Запросы к gRPC-серверу удобно делать из терминала через `grpcurl` или `buf curl`.

## Сервер

```go
type server struct {
	llmv1.UnimplementedCompletionServer // совместимость при добавлении методов
	llm LLM
}

func (s *server) Complete(ctx context.Context, req *llmv1.CompleteRequest) (*llmv1.CompleteResponse, error) {
	if req.GetPrompt() == "" {
		return nil, status.Error(codes.InvalidArgument, "prompt is required")
	}
	text, err := s.llm.Complete(ctx, req.GetPrompt())
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "llm: %v", err)
	}
	return &llmv1.CompleteResponse{Text: text}, nil
}

func (s *server) Stream(req *llmv1.CompleteRequest, stream llmv1.Completion_StreamServer) error {
	for tok := range s.llm.Tokens(stream.Context(), req.GetPrompt()) {
		if err := stream.Send(&llmv1.Token{Text: tok}); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	ln, _ := net.Listen("tcp", ":9090")
	g := grpc.NewServer(grpc.ChainUnaryInterceptor(loggingInterceptor))
	llmv1.RegisterCompletionServer(g, &server{llm: newLLM()})
	g.Serve(ln)
}
```

## Клиент

```go
conn, err := grpc.NewClient("llm-gateway:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
	log.Fatal(err)
}
defer conn.Close()
c := llmv1.NewCompletionClient(conn)

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // дедлайн передаётся серверу
defer cancel()
resp, err := c.Complete(ctx, &llmv1.CompleteRequest{Prompt: "Привет"})
if status.Code(err) == codes.InvalidArgument { /* ... */ }
```

## Interceptors

Аналог middleware: логирование, метрики, аутентификация, повторы.

```go
func loggingInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := h(ctx, req)
	slog.Info("grpc", "method", info.FullMethod, "code", status.Code(err), "dur", time.Since(start))
	return resp, err
}
```

**Альтернатива:** [Connect](https://connectrpc.com/) (`connectrpc.com/connect`) — тот же Protobuf-контракт, но работает поверх обычного `net/http`, поддерживает gRPC, gRPC-Web и JSON по HTTP/1.1. Удобно, когда клиент — браузер.

## Проверьте себя

```quiz
? Откуда берётся Go-код клиента и сервера gRPC?
- пишется вручную
+ генерируется из `.proto`-файла (`protoc` или `buf generate`)
- скачивается с сервера при первом подключении
- создаётся через рефлексию во время работы

? На каком протоколе работает gRPC?
- HTTP/1.1 и JSON
+ HTTP/2 и Protocol Buffers
- WebSocket
- UDP

? Что такое interceptor в gRPC?
- генератор кода
+ промежуточный слой вокруг вызовов, как middleware в HTTP: логи, метрики, аутентификация
- балансировщик нагрузки
- формат сериализации
```
