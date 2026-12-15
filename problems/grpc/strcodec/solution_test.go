package strcodec

import (
	"slices"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	for _, strs := range [][]string{
		{},
		{""},
		{"", ""},
		{"lint", "code", "love", "you"},
		{"5#abc", "#", "12#"}, // разделитель и цифры внутри строк
		{"привет", "🙂"},
	} {
		got, err := Decode(Encode(strs))
		if err != nil || !slices.Equal(got, strs) {
			t.Errorf("Decode(Encode(%q)) = %q, %v", strs, got, err)
		}
	}
}

func TestCorrupt(t *testing.T) {
	for _, s := range []string{"3#ab", "x#a", "-1#", "abc", "01#a", "+1#a"} {
		if _, err := Decode(s); err == nil {
			t.Errorf("Decode(%q) без ошибки", s)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add("a", "#", "")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		in := []string{a, b, c}
		got, err := Decode(Encode(in))
		if err != nil || !slices.Equal(got, in) {
			t.Fatalf("%q → %q, %v", in, got, err)
		}
	})
}

func FuzzDecode(f *testing.F) {
	f.Add("3#abc0#")
	f.Fuzz(func(t *testing.T, s string) {
		strs, err := Decode(s)
		if err != nil {
			return
		}
		// Всё, что разобралось без ошибки, кодируется обратно в ту же строку.
		if Encode(strs) != s {
			t.Fatalf("Encode(Decode(%q)) = %q", s, Encode(strs))
		}
	})
}
