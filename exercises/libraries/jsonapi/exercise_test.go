package jsonapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(method, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(method, "/sum", strings.NewReader(body)))
	return w
}

func TestSum(t *testing.T) {
	w := do(http.MethodPost, `{"numbers":[1,2,3.5]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("код %d, тело %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q", ct)
	}
	var got struct{ Sum float64 }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Sum != 6.5 {
		t.Fatalf("тело %s, sum = %v", w.Body, got.Sum)
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		name, method, body string
		code               int
	}{
		{"метод", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"битый JSON", http.MethodPost, `{"numbers":[1,`, http.StatusBadRequest},
		{"неизвестное поле", http.MethodPost, `{"numbers":[1],"extra":true}`, http.StatusBadRequest},
		{"пустой список", http.MethodPost, `{"numbers":[]}`, http.StatusBadRequest},
		{"большое тело", http.MethodPost, `{"numbers":[` + strings.Repeat("1,", 600_000) + `1]}`, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := do(tc.method, tc.body)
			if w.Code != tc.code {
				t.Fatalf("код %d, want %d", w.Code, tc.code)
			}
			if tc.code == http.StatusMethodNotAllowed && w.Header().Get("Allow") != http.MethodPost {
				t.Fatal("нет заголовка Allow: POST")
			}
			if tc.code == http.StatusBadRequest {
				var e struct{ Error string }
				if json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error == "" {
					t.Fatalf("ожидался JSON с полем error, тело %s", w.Body)
				}
			}
		})
	}
}
