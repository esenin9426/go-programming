package options

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	s, err := NewServer(":8080")
	if err != nil {
		t.Fatal(err)
	}
	if s.Addr != ":8080" || s.ReadTimeout != 5*time.Second || s.WriteTimeout != 10*time.Second ||
		s.MaxBodyBytes != 1<<20 || s.Logger == nil {
		t.Fatalf("значения по умолчанию: %+v", s)
	}
}

func TestOptions(t *testing.T) {
	l := slog.New(slog.DiscardHandler)
	s, err := NewServer(":1", WithMaxBody(10), WithTimeouts(time.Second, 2*time.Second), WithLogger(l), WithMaxBody(20))
	if err != nil {
		t.Fatal(err)
	}
	if s.MaxBodyBytes != 20 || s.ReadTimeout != time.Second || s.WriteTimeout != 2*time.Second || s.Logger != l {
		t.Fatalf("%+v", s)
	}
}

func TestInvalid(t *testing.T) {
	for name, opts := range map[string][]Option{
		"WithTimeouts": {WithTimeouts(0, time.Second)},
		"WithMaxBody":  {WithMaxBody(-1)},
		"WithLogger":   {WithLogger(nil)},
	} {
		_, err := NewServer(":1", opts...)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: ждали ошибку с именем опции, получили %v", name, err)
		}
	}
	if _, err := NewServer(""); err == nil {
		t.Error("пустой адрес должен быть ошибкой")
	}
}
