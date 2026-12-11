package romantoint

import "testing"

func TestRomanToInt(t *testing.T) {
	for in, want := range map[string]int{"III": 3, "LVIII": 58, "MCMXCIV": 1994, "IV": 4} {
		if got := RomanToInt(in); got != want {
			t.Errorf("RomanToInt(%q) = %d, want %d", in, got, want)
		}
	}
}
