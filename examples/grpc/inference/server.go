package inference

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	inferencev1 "github.com/esenin9426/go-programming/examples/grpc/gen/inference/v1"
)

const (
	defaultMaxTokens = 256
	maxPromptBytes   = 64 << 10
	chunkRunes       = 500
)

// Server реализует inferencev1.InferenceServiceServer.
type Server struct {
	// Встраивание обязательно: если в .proto появится новый метод, старый
	// сервер скомпилируется и ответит на него codes.Unimplemented.
	inferencev1.UnimplementedInferenceServiceServer

	Model Model
}

// Complete — унарный вызов.
func (s *Server) Complete(ctx context.Context, req *inferencev1.CompleteRequest) (*inferencev1.CompleteResponse, error) {
	maxTokens, err := validate(req.GetPrompt(), req.GetMaxTokens())
	if err != nil {
		return nil, err
	}
	start := time.Now()
	var b strings.Builder
	n := 0
	for tok, err := range s.Model.Generate(ctx, req.GetPrompt(), maxTokens) {
		if err != nil {
			return nil, toStatus(err)
		}
		b.WriteString(tok)
		n++
	}
	return &inferencev1.CompleteResponse{
		Text:    b.String(),
		Usage:   usage(req.GetPrompt(), n),
		Latency: durationpb.New(time.Since(start)),
	}, nil
}

// StreamComplete — серверный стриминг: токены по мере генерации, в конце usage.
func (s *Server) StreamComplete(req *inferencev1.StreamCompleteRequest, stream inferencev1.InferenceService_StreamCompleteServer) error {
	maxTokens, err := validate(req.GetPrompt(), req.GetMaxTokens())
	if err != nil {
		return err
	}
	n := 0
	for tok, err := range s.Model.Generate(stream.Context(), req.GetPrompt(), maxTokens) {
		if err != nil {
			return toStatus(err)
		}
		// Send блокируется, если клиент читает медленно (управление потоком HTTP/2),
		// и возвращает ошибку, если клиент ушёл.
		if err := stream.Send(&inferencev1.StreamCompleteResponse{
			Event: &inferencev1.StreamCompleteResponse_Token{Token: tok},
		}); err != nil {
			return err
		}
		n++
	}
	return stream.Send(&inferencev1.StreamCompleteResponse{
		Event: &inferencev1.StreamCompleteResponse_Usage{Usage: usage(req.GetPrompt(), n)},
	})
}

// IndexDocuments — клиентский стриминг: читаем документы до io.EOF, отвечаем итогом.
func (s *Server) IndexDocuments(stream inferencev1.InferenceService_IndexDocumentsServer) error {
	res := &inferencev1.IndexDocumentsResponse{}
	for {
		doc, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return stream.SendAndClose(res)
		}
		if err != nil {
			return err
		}
		n := utf8.RuneCountInString(strings.TrimSpace(doc.GetText()))
		if n == 0 {
			res.Skipped = append(res.Skipped, doc.GetSource())
			continue
		}
		res.Documents++
		res.Chunks += int32((n + chunkRunes - 1) / chunkRunes) //nolint:gosec // документ ограничен размером сообщения (4 МБ)
	}
}

// Chat — двунаправленный стриминг: на каждую реплику клиента — ответ модели.
func (s *Server) Chat(stream inferencev1.InferenceService_ChatServer) error {
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil // клиент закончил разговор
		}
		if err != nil {
			return err
		}
		if msg.GetText() == "/ping" {
			if err := stream.Send(&inferencev1.ChatResponse{
				Role: inferencev1.ChatResponse_ROLE_SYSTEM, Text: "pong",
			}); err != nil {
				return err
			}
			continue
		}
		var b strings.Builder
		for tok, err := range s.Model.Generate(stream.Context(), msg.GetText(), defaultMaxTokens) {
			if err != nil {
				return toStatus(err)
			}
			b.WriteString(tok)
		}
		if err := stream.Send(&inferencev1.ChatResponse{
			Role: inferencev1.ChatResponse_ROLE_ASSISTANT, Text: b.String(),
		}); err != nil {
			return err
		}
	}
}

// validate проверяет запрос и возвращает ошибки с кодом InvalidArgument:
// клиент поймёт, что повторять такой запрос бессмысленно.
func validate(prompt string, maxTokens int32) (int, error) {
	switch {
	case strings.TrimSpace(prompt) == "":
		return 0, status.Error(codes.InvalidArgument, "prompt is required")
	case len(prompt) > maxPromptBytes:
		return 0, status.Errorf(codes.InvalidArgument, "prompt is longer than %d bytes", maxPromptBytes)
	case maxTokens < 0:
		return 0, status.Error(codes.InvalidArgument, "max_tokens must be >= 0")
	case maxTokens == 0:
		return defaultMaxTokens, nil
	}
	return int(maxTokens), nil
}

// toStatus переводит ошибку в gRPC-статус. Отмена и дедлайн становятся
// Canceled и DeadlineExceeded, остальное — Unavailable: модель недоступна,
// запрос можно повторить.
func toStatus(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	if st := status.FromContextError(err); st.Code() != codes.Unknown {
		return st.Err()
	}
	return status.Errorf(codes.Unavailable, "model: %v", err)
}

func usage(prompt string, completion int) *inferencev1.Usage {
	return &inferencev1.Usage{
		PromptTokens:     int32(len(strings.Fields(prompt))), //nolint:gosec // промпт не длиннее 64 КБ
		CompletionTokens: int32(completion),                  //nolint:gosec // ограничено max_tokens (int32)
	}
}
