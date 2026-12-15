// Package logdedup — LeetCode 359. Logger Rate Limiter и то же самое как
// обработчик slog.
//
// Сервис в беде пишет одну и ту же ошибку тысячи раз в секунду: логи
// дорожают, а нужные строки тонут. Решение — пропускать одно сообщение
// за окно и считать, сколько повторов было подавлено.
package logdedup

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Logger — задача LeetCode: печатать сообщение, только если такое же не
// печаталось последние 10 секунд.
type Logger struct {
	next map[string]int // сообщение → время, с которого его снова можно печатать
}

func Constructor() Logger { return Logger{next: map[string]int{}} }

func (l *Logger) ShouldPrintMessage(timestamp int, message string) bool {
	if timestamp < l.next[message] {
		return false
	}
	l.next[message] = timestamp + 10
	return true
}

// Handler — обёртка над slog.Handler с той же идеей: одна запись с одинаковыми
// уровнем и текстом за Window. Первая запись после окна получает атрибут
// suppressed — сколько повторов было выброшено.
type Handler struct {
	slog.Handler
	Window time.Duration
	Now    func() time.Time

	st *state // общее для копий из WithAttrs: окно на весь логгер
}

type state struct {
	mu   sync.Mutex
	seen map[key]*entry
}

type key struct {
	level slog.Level
	msg   string
}

type entry struct {
	until      time.Time
	suppressed int
}

func New(h slog.Handler, window time.Duration) *Handler {
	return &Handler{Handler: h, Window: window, Now: time.Now, st: &state{seen: map[key]*entry{}}}
}

func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	k := key{r.Level, r.Message}
	now := h.Now()
	h.st.mu.Lock()
	e := h.st.seen[k]
	if e != nil && now.Before(e.until) {
		e.suppressed++
		h.st.mu.Unlock()
		return nil
	}
	suppressed := 0
	if e != nil {
		suppressed = e.suppressed
	}
	h.st.seen[k] = &entry{until: now.Add(h.Window)}
	h.st.mu.Unlock()

	if suppressed > 0 {
		r = r.Clone()
		r.AddAttrs(slog.Int("suppressed", suppressed))
	}
	return h.Handler.Handle(ctx, r)
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.Handler = h.Handler.WithAttrs(attrs)
	return &c
}

func (h *Handler) WithGroup(name string) slog.Handler {
	c := *h
	c.Handler = h.Handler.WithGroup(name)
	return &c
}
