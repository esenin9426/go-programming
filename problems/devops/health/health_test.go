package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReadyz(t *testing.T) {
	dbErr := errors.New("db down")
	var dbFail bool
	h := New(50*time.Millisecond, map[string]Checker{
		"db": func(context.Context) error {
			if dbFail {
				return dbErr
			}
			return nil
		},
		"slow": func(ctx context.Context) error { <-ctx.Done(); return nil },
	})
	mux := http.NewServeMux()
	h.Register(mux)

	get := func(path string) int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code
	}
	if get("/readyz") != 200 {
		t.Fatal("should be ready")
	}
	dbFail = true
	if get("/readyz") != 503 {
		t.Fatal("should be not ready when db fails")
	}
	if get("/livez") != 200 {
		t.Fatal("liveness must not depend on db")
	}
	dbFail = false
	h.Drain()
	if get("/readyz") != 503 {
		t.Fatal("should be not ready while draining")
	}
}
