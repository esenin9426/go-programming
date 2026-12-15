package validparens

import (
	"strings"
	"testing"
)

func TestExamples(t *testing.T) {
	for s, want := range map[string]bool{
		"()": true, "()[]{}": true, "{[]}": true, "": true,
		"(]": false, "([)]": false, "(": false, "]": false, "(a)": false,
	} {
		if got := IsValid(s); got != want {
			t.Errorf("IsValid(%q) = %v, want %v", s, got, want)
		}
	}
}

// build превращает произвольные байты в правильную скобочную строку:
// байты — «программа» для грамматики S → "" | (S) | [S] | {S} | SS.
func build(data []byte) string {
	var b strings.Builder
	var open []byte
	closer := map[byte]byte{'(': ')', '[': ']', '{': '}'}
	for _, c := range data {
		if c%2 == 0 || len(open) == 0 {
			o := "([{"[int(c/2)%3]
			b.WriteByte(o)
			open = append(open, o)
		} else {
			b.WriteByte(closer[open[len(open)-1]])
			open = open[:len(open)-1]
		}
	}
	for i := len(open) - 1; i >= 0; i-- {
		b.WriteByte(closer[open[i]])
	}
	return b.String()
}

func FuzzProperties(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3}, uint16(0))
	f.Add([]byte{4, 2, 0, 1, 1, 1}, uint16(3))
	f.Fuzz(func(t *testing.T, data []byte, cut uint16) {
		s := build(data)
		if !IsValid(s) {
			t.Fatalf("построенная строка %q должна быть валидной", s)
		}
		if !IsValid("("+s+")") || !IsValid(s+s) {
			t.Fatalf("обёртка или повтор %q должны остаться валидными", s)
		}
		if len(s) > 0 {
			i := int(cut) % len(s)
			if broken := s[:i] + s[i+1:]; IsValid(broken) {
				t.Fatalf("%q без символа %d (%q) не может быть валидной", s, i, broken)
			}
		}
	})
}

// Произвольная строка: решение не паникует, а результат совпадает с
// проверкой на других скобках (свойство не зависит от вида скобок).
func FuzzNoPanic(f *testing.F) {
	f.Add("([]){}")
	f.Fuzz(func(t *testing.T, s string) {
		got := IsValid(s)
		swapped := strings.NewReplacer("(", "[", ")", "]", "[", "(", "]", ")").Replace(s)
		if IsValid(swapped) != got {
			t.Fatalf("IsValid(%q)=%v, а для %q — %v", s, got, swapped, !got)
		}
	})
}
