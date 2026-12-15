package timeout

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestEncode(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                       "0n",
		-time.Second:            "0n",
		1:                       "1n",
		99_999_999:              "99999999n",
		100_000_000:             "100000u",
		100_000_001:             "100001u", // округление вверх
		1500 * time.Millisecond: "1500000u",
		time.Hour:               "3600000m",
		30 * 24 * time.Hour:     "2592000S",
		math.MaxInt64:           "2562048H",
	} {
		if got := EncodeTimeout(d); got != want {
			t.Errorf("EncodeTimeout(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	for s, want := range map[string]time.Duration{
		"0n":        0,
		"100m":      100 * time.Millisecond,
		"30S":       30 * time.Second,
		"5M":        5 * time.Minute,
		"2H":        2 * time.Hour,
		"7u":        7 * time.Microsecond,
		"99999999H": math.MaxInt64,
	} {
		got, err := ParseTimeout(s)
		if err != nil || got != want {
			t.Errorf("ParseTimeout(%q) = %v, %v; want %v", s, got, err, want)
		}
	}
	for _, s := range []string{"", "m", "10", "10s", "10x", "-1S", "+1S", "123456789S", "1.5S", " 1S"} {
		if _, err := ParseTimeout(s); !errors.Is(err, ErrBadTimeout) {
			t.Errorf("ParseTimeout(%q): err = %v, want ErrBadTimeout", s, err)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add(int64(1500 * time.Millisecond))
	f.Fuzz(func(t *testing.T, n int64) {
		d := time.Duration(n)
		s := EncodeTimeout(d)
		if len(s) > 9 {
			t.Fatalf("EncodeTimeout(%v) = %q: больше 8 цифр", d, s)
		}
		got, err := ParseTimeout(s)
		if err != nil {
			t.Fatalf("ParseTimeout(%q): %v", s, err)
		}
		if d <= 0 {
			if got != 0 {
				t.Fatalf("%v → %q → %v", d, s, got)
			}
			return
		}
		// Таймаут не становится короче, а потеря точности меньше
		// одной миллионной (8 значащих цифр).
		if got < d || float64(got-d) > float64(d)/1e6+1 {
			t.Fatalf("%v → %q → %v", d, s, got)
		}
	})
}
