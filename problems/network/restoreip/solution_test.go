package restoreip

import (
	"slices"
	"testing"
)

func TestRestoreIPAddresses(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"25525511135", []string{"255.255.11.135", "255.255.111.35"}},
		{"0000", []string{"0.0.0.0"}},
		{"101023", []string{"1.0.10.23", "1.0.102.3", "10.1.0.23", "10.10.2.3", "101.0.2.3"}},
		{"1111111111111", nil},
		{"123", nil},
	}
	for _, tt := range tests {
		got := RestoreIPAddresses(tt.in)
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.in, got, tt.want)
		}
	}
}
