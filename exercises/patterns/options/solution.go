//go:build solution

package options

import (
	"errors"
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
	return func(s *Server) error {
		if read <= 0 || write <= 0 {
			return errors.New("WithTimeouts: таймауты должны быть больше нуля")
		}
		s.ReadTimeout, s.WriteTimeout = read, write
		return nil
	}
}

func WithMaxBody(n int64) Option {
	return func(s *Server) error {
		if n <= 0 {
			return errors.New("WithMaxBody: размер должен быть больше нуля")
		}
		s.MaxBodyBytes = n
		return nil
	}
}

func WithLogger(l *slog.Logger) Option {
	return func(s *Server) error {
		if l == nil {
			return errors.New("WithLogger: логгер не может быть nil")
		}
		s.Logger = l
		return nil
	}
}

func NewServer(addr string, opts ...Option) (*Server, error) {
	if addr == "" {
		return nil, errors.New("адрес не задан")
	}
	s := &Server{Addr: addr, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second,
		MaxBodyBytes: 1 << 20, Logger: slog.Default()}
	for _, o := range opts {
		if err := o(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}
