// Package obs — наблюдаемость сервиса из модуля 11: логи slog со связью с
// трейсами, метрики Prometheus и трейсинг OpenTelemetry.
package obs

import (
	"context"
	"io"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// NewLogger — JSON-лог для продакшена: каждая запись внутри запроса получает
// trace_id и span_id, а значения секретных полей заменяются.
func NewLogger(w io.Writer, level slog.Leveler) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redact,
	})
	return slog.New(TraceHandler{h})
}

// TraceHandler добавляет к записи идентификаторы текущего спана из контекста.
// По trace_id из лога в Grafana или Jaeger открывается весь путь запроса.
// Работает только с методами *Context: log.InfoContext(ctx, ...).
type TraceHandler struct {
	slog.Handler
}

func (h TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r = r.Clone() // документация slog: менять Record можно только после Clone
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs и WithGroup обязаны вернуть TraceHandler: иначе после
// log.With(...) обёртка потеряется и trace_id исчезнет из логов.
func (h TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return TraceHandler{h.Handler.WithAttrs(attrs)}
}

func (h TraceHandler) WithGroup(name string) slog.Handler {
	return TraceHandler{h.Handler.WithGroup(name)}
}

// secretKeys — точные имена полей. Поиск подстроки ("token") здесь опасен:
// он прятал бы и prompt_tokens — первая версия курса так и сделала.
var secretKeys = map[string]bool{
	"password": true, "token": true, "access_token": true, "refresh_token": true,
	"api_key": true, "authorization": true, "secret": true, "client_secret": true,
}

// redact — последняя линия защиты: даже если кто-то запишет в лог поле
// password, значение не попадёт в систему логов.
func redact(_ []string, a slog.Attr) slog.Attr {
	if secretKeys[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "[REDACTED]")
	}
	return a
}

// Secret — строка, которая никогда не печатается в лог: slog вызывает
// LogValue, а не String. Удобно для ключей в структурах конфигурации.
type Secret string

func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }
