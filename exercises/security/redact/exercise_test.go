package redact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

type Config struct {
	DB   Secret
	Port int
}

const pw = "p@ssw0rd-123"

func TestFmt(t *testing.T) {
	c := Config{DB: pw, Port: 5432}
	for _, f := range []string{"%v", "%s", "%+v", "%#v"} {
		for _, v := range []any{c, c.DB, &c} {
			if out := fmt.Sprintf(f, v); strings.Contains(out, pw) {
				t.Errorf("fmt %s выводит секрет: %s", f, out)
			}
		}
	}
	if c.DB.Reveal() != pw {
		t.Fatal("Reveal должен возвращать значение")
	}
}

func TestSlogAndJSON(t *testing.T) {
	c := Config{DB: pw, Port: 5432}
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("старт", "db", c.DB, "cfg", c)
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("старт", "db", c.DB)
	b, _ := json.Marshal(c)
	buf.Write(b)
	if strings.Contains(buf.String(), pw) {
		t.Fatalf("секрет в логе или JSON:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "[скрыто]") {
		t.Fatalf("ожидали [скрыто]:\n%s", buf.String())
	}
}

func TestRedactURL(t *testing.T) {
	got := RedactURL("postgres://app:" + pw + "@db.internal:5432/notes?sslmode=require")
	if strings.Contains(got, pw) || got != "postgres://app:xxxxx@db.internal:5432/notes?sslmode=require" {
		t.Fatal(got)
	}
	bad := "postgres://app:" + pw + "@db host/%zz"
	if got := RedactURL(bad); strings.Contains(got, pw) {
		t.Fatalf("некорректный URL с паролем вернулся как есть: %s", got)
	}
}
