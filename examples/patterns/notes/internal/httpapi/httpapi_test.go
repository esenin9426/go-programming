package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/httpapi"
	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/memory"
	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/note"
)

// Сборка зависимостей вручную — та же, что в main, но с часами для теста.
func newServer() http.Handler {
	svc := note.NewService(memory.New(), func() time.Time { return time.Unix(0, 0) })
	return httpapi.New(svc, slog.New(slog.DiscardHandler))
}

func do(h http.Handler, method, path, user, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != "" {
		r.Header.Set("X-User", user)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	b, _ := io.ReadAll(w.Body)
	return w.Code, strings.TrimSpace(string(b))
}

func TestFlow(t *testing.T) {
	h := newServer()
	tests := []struct {
		name, method, path, user, body string
		code                           int
		want                           string
	}{
		{"без пользователя", "GET", "/notes", "", "", 401, ""},
		{"пустой список", "GET", "/notes", "ann", "", 200, "[]"},
		{"создание", "POST", "/notes", "ann", `{"title":" Купить молоко ","body":"2 л"}`, 201, `{"id":1,"title":"Купить молоко","body":"2 л"}`},
		{"валидация", "POST", "/notes", "ann", `{"title":""}`, 422, `{"error":"title: не может быть пустым"}`},
		{"плохой JSON", "POST", "/notes", "ann", `{`, 400, ""},
		{"чтение", "GET", "/notes/1", "ann", "", 200, `{"id":1,"title":"Купить молоко","body":"2 л"}`},
		{"чужая заметка", "GET", "/notes/1", "bob", "", 404, ""},
		{"нечисловой id", "GET", "/notes/x", "ann", "", 400, ""},
		{"удаление чужой", "DELETE", "/notes/1", "bob", "", 404, ""},
		{"удаление", "DELETE", "/notes/1", "ann", "", 204, ""},
		{"после удаления", "GET", "/notes/1", "ann", "", 404, ""},
	}
	for _, tt := range tests {
		code, body := do(h, tt.method, tt.path, tt.user, tt.body)
		if code != tt.code {
			t.Errorf("%s: код %d, want %d (%s)", tt.name, code, tt.code, body)
		}
		if tt.want != "" && body != tt.want {
			t.Errorf("%s: тело %s, want %s", tt.name, body, tt.want)
		}
	}
}
