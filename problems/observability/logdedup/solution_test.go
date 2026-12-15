package logdedup

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLeetCode(t *testing.T) {
	l := Constructor()
	steps := []struct {
		ts   int
		msg  string
		want bool
	}{
		{1, "foo", true}, {2, "bar", true}, {3, "foo", false},
		{8, "bar", false}, {10, "foo", false}, {11, "foo", true},
	}
	for _, s := range steps {
		if got := l.ShouldPrintMessage(s.ts, s.msg); got != s.want {
			t.Errorf("(%d, %q) = %v, want %v", s.ts, s.msg, got, s.want)
		}
	}
}

func TestHandler(t *testing.T) {
	var buf bytes.Buffer
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	h := New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{} // время мешает сравнению
			}
			return a
		},
	}), time.Second)
	h.Now = func() time.Time { return now }
	log := slog.New(h).With("svc", "askd")

	for range 5 {
		log.Error("база недоступна")
	}
	log.Warn("база недоступна") // другой уровень — другое сообщение
	now = now.Add(1500 * time.Millisecond)
	log.Error("база недоступна")

	want := `level=ERROR msg="база недоступна" svc=askd
level=WARN msg="база недоступна" svc=askd
level=ERROR msg="база недоступна" svc=askd suppressed=4
`
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestHandlerConcurrent(t *testing.T) {
	var buf safeBuffer
	log := slog.New(New(slog.NewTextHandler(&buf, nil), time.Hour))
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			for range 50 {
				log.Info("одно и то же")
			}
		})
	}
	wg.Wait()
	if n := strings.Count(buf.String(), "\n"); n != 1 {
		t.Errorf("строк: %d, want 1", n)
	}
}

type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *safeBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
