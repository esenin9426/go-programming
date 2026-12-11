//go:build !solution

// Упражнение: функциональные опции с проверкой.
//
// NewServer(addr, opts...) создаёт конфигурацию сервера. Значения по
// умолчанию: ReadTimeout 5s, WriteTimeout 10s, MaxBodyBytes 1 МБ (1<<20),
// Logger — slog.Default().
//
// Опции:
//
//   - WithTimeouts(read, write) — оба значения должны быть > 0;
//   - WithMaxBody(n) — n > 0;
//   - WithLogger(l) — l не nil.
//
// Некорректная опция — ошибка из NewServer, в тексте которой есть имя
// опции (например, "WithMaxBody: ..."). Пустой addr — тоже ошибка.
// Опции применяются по порядку: последняя побеждает.
package options

import (
	"log/slog"
	"time"
)

type Server struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxBodyBytes int64
	Logger       *slog.Logger
}

type Option func(*Server) error

func WithTimeouts(read, write time.Duration) Option {
	panic("TODO: реализуйте")
}

func WithMaxBody(n int64) Option {
	panic("TODO: реализуйте")
}

func WithLogger(l *slog.Logger) Option {
	panic("TODO: реализуйте")
}

func NewServer(addr string, opts ...Option) (*Server, error) {
	panic("TODO: реализуйте")
}
