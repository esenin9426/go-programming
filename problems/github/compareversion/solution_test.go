package compareversion

import (
	"slices"
	"testing"

	"golang.org/x/mod/semver"
)

func TestCompareVersion(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{
		{"1.2", "1.10", -1},
		{"1.01", "1.001", 0},
		{"1.0", "1.0.0.0", 0},
		{"0.1", "1.1", -1},
		{"7.5.2.4", "7.5.3", -1},
	} {
		if got := CompareVersion(tt.a, tt.b); got != tt.want {
			t.Errorf("CompareVersion(%s, %s) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

// Порядок из спецификации semver.org.
var ordered = []string{
	"v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta",
	"v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.2.0", "v1.10.0", "v2.0.0",
}

func TestSemverOrder(t *testing.T) {
	for i := range len(ordered) - 1 {
		a, _ := Parse(ordered[i])
		b, _ := Parse(ordered[i+1])
		if Compare(a, b) != -1 || Compare(b, a) != 1 {
			t.Errorf("%s должна быть меньше %s", ordered[i], ordered[i+1])
		}
	}
}

// Сверяемся с golang.org/x/mod/semver — его использует сам go.
func TestMatchesXMod(t *testing.T) {
	vs := append(slices.Clone(ordered), "v1.0.0+build.5", "v0.0.1", "v1.2.3-0.20240101-abcdef")
	for _, a := range vs {
		for _, b := range vs {
			pa, ok1 := Parse(a)
			pb, ok2 := Parse(b)
			if !ok1 || !ok2 {
				t.Fatalf("не разобралось: %s %s", a, b)
			}
			if got, want := Compare(pa, pb), semver.Compare(a, b); got != want {
				t.Errorf("Compare(%s, %s) = %d, x/mod/semver = %d", a, b, got, want)
			}
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, s := range []string{"1.2.3", "v1.2", "v01.2.3", "v1.2.3-", "vx.y.z"} {
		if _, ok := Parse(s); ok {
			t.Errorf("Parse(%q) должна вернуть false", s)
		}
	}
}
