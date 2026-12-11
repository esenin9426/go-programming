package ssrf

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestAllowed(t *testing.T) {
	for addr, want := range map[string]bool{
		"8.8.8.8":          true,
		"93.184.215.14":    true,
		"2606:4700::1111":  true,
		"127.0.0.1":        false,
		"::1":              false,
		"10.1.2.3":         false,
		"172.20.0.5":       false,
		"192.168.1.1":      false,
		"169.254.169.254":  false,
		"0.0.0.0":          false,
		"100.64.1.1":       false,
		"::ffff:127.0.0.1": false,
		"fd00::1":          false,
	} {
		if got := Allowed(netip.MustParseAddr(addr)); got != want {
			t.Errorf("Allowed(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestClientBlocksLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("секрет")) }))
	defer srv.Close()
	c := NewClient(2 * time.Second)
	_, err := c.Get(srv.URL) // 127.0.0.1
	if !errors.Is(err, ErrForbiddenAddr) {
		t.Fatalf("ждали ErrForbiddenAddr, получили %v", err)
	}
	// «localhost» по имени — то же самое: проверяется IP после DNS.
	_, err = c.Get("http://localhost:" + srv.URL[len("http://127.0.0.1:"):])
	if !errors.Is(err, ErrForbiddenAddr) {
		t.Fatalf("localhost: %v", err)
	}
}
