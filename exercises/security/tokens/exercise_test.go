package tokens

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func TestNewKey(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		key, hash := NewKey()
		if !strings.HasPrefix(key, "sk_") {
			t.Fatalf("нет префикса: %q", key)
		}
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(key, "sk_"))
		if err != nil || len(raw) != 32 {
			t.Fatalf("после префикса должно быть 32 байта в base64url: %q", key)
		}
		sum := sha256.Sum256([]byte(key))
		if hash != hex.EncodeToString(sum[:]) {
			t.Fatal("хэш должен быть hex(sha256(ключ))")
		}
		if seen[key] {
			t.Fatal("ключи повторяются")
		}
		seen[key] = true
	}
}

func TestCheck(t *testing.T) {
	key, hash := NewKey()
	s := &Store{Hashes: map[string]string{hash: "acme"}}
	if owner, ok := s.Check(key); !ok || owner != "acme" {
		t.Fatal("верный ключ не прошёл")
	}
	other, _ := NewKey()
	for _, bad := range []string{other, "", hash, key[3:], key + "x"} {
		if _, ok := s.Check(bad); ok {
			t.Errorf("ключ %q не должен проходить", bad)
		}
	}
}
