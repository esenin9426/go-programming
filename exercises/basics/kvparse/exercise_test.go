package kvparse

import (
	"errors"
	"maps"
	"testing"
)

func TestParseOK(t *testing.T) {
	got, err := Parse("# конфиг\nhost = localhost\n\nport=8080\nname = a=b\n")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host": "localhost", "port": "8080", "name": "a=b"}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		in   string
		line int
		err  error
	}{
		{"a = 1\nbroken", 2, ErrNoEquals},
		{"\n\n = 1", 3, ErrEmptyKey},
		{"a=1\n# c\na=2", 3, ErrDuplicate},
	}
	for _, tt := range tests {
		_, err := Parse(tt.in)
		if !errors.Is(err, tt.err) {
			t.Errorf("Parse(%q): errors.Is(err, %v) = false, err = %v", tt.in, tt.err, err)
			continue
		}
		var le *LineError
		if !errors.As(err, &le) {
			t.Errorf("Parse(%q): ошибка должна быть *LineError, получили %T", tt.in, err)
			continue
		}
		if le.Line != tt.line {
			t.Errorf("Parse(%q): строка %d, want %d", tt.in, le.Line, tt.line)
		}
		if le.Error() == "" {
			t.Errorf("пустой текст ошибки")
		}
	}
}
