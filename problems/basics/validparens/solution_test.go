package validparens

import "testing"

func TestIsValid(t *testing.T) {
	cases := map[string]bool{"()": true, "()[]{}": true, "(]": false, "([)]": false, "{[]}": true, "(": false, "": true}
	for in, want := range cases {
		if got := IsValid(in); got != want {
			t.Errorf("IsValid(%q) = %v, want %v", in, got, want)
		}
	}
}
