package traceparent

import (
	"errors"
	"testing"
)

const example = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

func TestParse(t *testing.T) {
	tp, err := Parse(example)
	if err != nil {
		t.Fatal(err)
	}
	if tp.TraceID[0] != 0x4b || tp.TraceID[15] != 0x36 || tp.ParentID[0] != 0x00 || tp.ParentID[7] != 0xb7 {
		t.Errorf("tp = %+v", tp)
	}
	if !tp.Sampled() {
		t.Error("флаг 01 — трейс записывается")
	}
	if tp.String() != example {
		t.Errorf("String() = %q", tp.String())
	}
	tp, err = Parse("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00")
	if err != nil || tp.Sampled() {
		t.Errorf("флаг 00: %v, %v", tp.Sampled(), err)
	}
}

func TestInvalid(t *testing.T) {
	for name, s := range map[string]string{
		"пусто":            "",
		"короче":           example[:54],
		"длиннее":          example + "0",
		"версия ff":        "ff" + example[2:],
		"версия 01":        "01" + example[2:],
		"заглавные":        "00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01",
		"не hex":           "00-4bf92f3577b34da6a3ce929d0e0e47zz-00f067aa0ba902b7-01",
		"разделитель":      "00_4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"нулевой trace-id": "00-00000000000000000000000000000000-00f067aa0ba902b7-01",
		"нулевой parent":   "00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"знак в флагах":    "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-+1",
	} {
		if _, err := Parse(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add(example)
	f.Fuzz(func(t *testing.T, s string) {
		tp, err := Parse(s)
		if err != nil {
			return
		}
		// Всё, что разобрано, собирается обратно в ту же строку.
		if tp.String() != s {
			t.Fatalf("Parse(%q).String() = %q", s, tp.String())
		}
	})
}
