package validip

import "testing"

func TestValidIPAddress(t *testing.T) {
	tests := []struct{ in, want string }{
		{"172.16.254.1", "IPv4"},
		{"2001:0db8:85a3:0:0:8A2E:0370:7334", "IPv6"},
		{"256.256.256.256", "Neither"},
		{"01.1.1.1", "Neither"},
		{"1.1.1.", "Neither"},
		{"1.1.1.1.", "Neither"},
		{"1e1.4.5.6", "Neither"},
		{"0.0.0.0", "IPv4"},
		{"2001:db8:85a3::8A2E:037j:7334", "Neither"},
		{"02001:0db8:85a3:0000:0000:8a2e:0370:7334", "Neither"},
		{"2001:0db8:85a3:0:0:8A2E:0370:7334:", "Neither"},
		{"::1", "Neither"},
	}
	for _, tt := range tests {
		if got := ValidIPAddress(tt.in); got != tt.want {
			t.Errorf("ValidIPAddress(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestKind(t *testing.T) {
	for in, want := range map[string]string{
		"172.16.254.1": "IPv4", "::1": "IPv6", "01.1.1.1": "Neither", "fe80::1%en0": "IPv6", "hello": "Neither",
	} {
		if got := Kind(in); got != want {
			t.Errorf("Kind(%q) = %s, want %s", in, got, want)
		}
	}
}

func FuzzValidIPAddress(f *testing.F) {
	for _, s := range []string{"1.2.3.4", "::1", "2001:db8:0:0:0:0:0:1", "1.2.3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// Всё, что ручной разбор признал IPv4, обязан признать и netip.
		if ValidIPAddress(s) == "IPv4" && Kind(s) != "IPv4" {
			t.Errorf("%q: ручной разбор сказал IPv4, netip — %s", s, Kind(s))
		}
	})
}
