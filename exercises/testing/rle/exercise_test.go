package rle

import (
	"bytes"
	"errors"
	"testing"
)

func TestEncode(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"a", "\x01a"},
		{"aaab", "\x03a\x01b"},
		{"abba", "\x01a\x02b\x01a"},
	} {
		if got := Encode([]byte(tc.in)); !bytes.Equal(got, []byte(tc.want)) {
			t.Errorf("Encode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	long := bytes.Repeat([]byte{'x'}, 600)
	if got, want := Encode(long), []byte{255, 'x', 255, 'x', 90, 'x'}; !bytes.Equal(got, want) {
		t.Errorf("серия из 600: %v, want %v", got, want)
	}
}

func TestDecodeCorrupt(t *testing.T) {
	for _, in := range [][]byte{{3}, {0, 'a'}, {2, 'a', 0, 'b'}} {
		if _, err := Decode(in); !errors.Is(err, ErrCorrupt) {
			t.Errorf("Decode(%v): err = %v, want ErrCorrupt", in, err)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	for _, seed := range []string{"", "a", "aaab", "abcabc", string(bytes.Repeat([]byte{0}, 300))} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		enc := Encode(data)
		got, err := Decode(enc)
		if err != nil {
			t.Fatalf("Decode(Encode(%q)): %v", data, err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("Decode(Encode(%q)) = %q", data, got)
		}
		if len(enc) > 2*len(data) {
			t.Fatalf("код длиннее 2×входа: %d > %d", len(enc), 2*len(data))
		}
	})
}

// Decode не должен паниковать ни на каких данных.
func FuzzDecode(f *testing.F) {
	f.Add([]byte{2, 'a', 1, 'b'})
	f.Fuzz(func(t *testing.T, enc []byte) {
		out, err := Decode(enc)
		if err != nil {
			return
		}
		back, err := Decode(Encode(out))
		if err != nil || !bytes.Equal(back, out) {
			t.Fatalf("Decode(Encode(%q)) = %q, %v", out, back, err)
		}
	})
}
