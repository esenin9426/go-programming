package envconfig

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Port: 8080, DatabaseURL: "postgres://x", LogLevel: "info", ShutdownTimeout: 10 * time.Second}
	if c != want {
		t.Fatalf("Load = %+v, want %+v", c, want)
	}
}

func TestValues(t *testing.T) {
	c, err := Load(env(map[string]string{
		"PORT": "9000", "DATABASE_URL": "postgres://y", "LOG_LEVEL": "debug", "SHUTDOWN_TIMEOUT": "1m",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 9000 || c.LogLevel != "debug" || c.ShutdownTimeout != time.Minute {
		t.Fatalf("Load = %+v", c)
	}
}

func TestAllErrorsAtOnce(t *testing.T) {
	_, err := Load(env(map[string]string{"PORT": "70000", "LOG_LEVEL": "verbose", "SHUTDOWN_TIMEOUT": "soon"}))
	if err == nil {
		t.Fatal("ожидались ошибки")
	}
	for _, name := range []string{"PORT", "DATABASE_URL", "LOG_LEVEL", "SHUTDOWN_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("в ошибке нет %s: %v", name, err)
		}
	}
	if _, err := Load(env(map[string]string{"DATABASE_URL": "x", "PORT": "abc"})); err == nil {
		t.Error("PORT=abc должен быть ошибкой")
	}
}
