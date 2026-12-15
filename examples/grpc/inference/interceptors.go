package inference

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Interceptors — middleware gRPC. Унарные оборачивают один вызов, потоковые —
// весь стрим. Порядок в grpc.ChainUnaryInterceptor: первый — внешний.

// UnaryLogging пишет одну строку лога на вызов: метод, код ответа, длительность.
func UnaryLogging(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := h(ctx, req)
		logCall(ctx, log, info.FullMethod, start, err)
		return resp, err
	}
}

// StreamLogging — то же для стримов: строка пишется, когда стрим закончился.
func StreamLogging(log *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		start := time.Now()
		err := h(srv, ss)
		logCall(ss.Context(), log, info.FullMethod, start, err)
		return err
	}
}

func logCall(ctx context.Context, log *slog.Logger, method string, start time.Time, err error) {
	code := status.Code(err)
	level := slog.LevelInfo
	if code == codes.Internal || code == codes.Unknown || code == codes.Unavailable {
		level = slog.LevelError
	}
	log.LogAttrs(ctx, level, "grpc",
		slog.String("method", method),
		slog.String("code", code.String()),
		slog.Duration("dur", time.Since(start)),
	)
}

// Auth проверяет ключ из метаданных «authorization: Bearer <ключ>».
// Проверка здоровья доступна без ключа всегда, другие методы — если их
// полное имя начинается с одного из префиксов Public.
type Auth struct {
	Keys   []string
	Public []string // например "/grpc.reflection." — схема API без ключа
}

func (a Auth) check(ctx context.Context, method string) error {
	if strings.HasPrefix(method, "/grpc.health.v1.Health/") {
		return nil
	}
	for _, p := range a.Public {
		if strings.HasPrefix(method, p) {
			return nil
		}
	}
	md, _ := metadata.FromIncomingContext(ctx) // ключи метаданных всегда в нижнем регистре
	for _, v := range md.Get("authorization") {
		key, ok := strings.CutPrefix(v, "Bearer ")
		if !ok {
			continue
		}
		for _, k := range a.Keys {
			if subtle.ConstantTimeCompare([]byte(key), []byte(k)) == 1 {
				return nil
			}
		}
	}
	return status.Error(codes.Unauthenticated, "invalid or missing API key")
}

func (a Auth) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if err := a.check(ctx, info.FullMethod); err != nil {
			return nil, err
		}
		return h(ctx, req)
	}
}

func (a Auth) Stream() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		if err := a.check(ss.Context(), info.FullMethod); err != nil {
			return err
		}
		return h(srv, ss)
	}
}

// UnaryRecovery превращает панику обработчика в codes.Internal. Без него
// паника в обработчике gRPC роняет весь процесс: в отличие от net/http,
// grpc-go не перехватывает паники.
func UnaryRecovery(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.ErrorContext(ctx, "panic", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(ctx, req)
	}
}

func StreamRecovery(log *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.ErrorContext(ss.Context(), "panic", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(srv, ss)
	}
}

// BearerToken — ключ на стороне клиента: grpc-go добавит его в метаданные
// каждого вызова (grpc.WithPerRPCCredentials).
type BearerToken struct {
	Token    string
	Insecure bool // true разрешает отправку без TLS — только для локальной разработки
}

func (b BearerToken) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + b.Token}, nil
}

func (b BearerToken) RequireTransportSecurity() bool { return !b.Insecure }
