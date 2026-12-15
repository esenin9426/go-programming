package keys

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateLookup(t *testing.T) {
	secret, k := Generate("k1", "red", []string{"developer"}, 60)
	if !strings.HasPrefix(secret, Prefix) || len(secret) != len(Prefix)+26 {
		t.Fatalf("secret = %q", secret)
	}
	if strings.Contains(k.Hash, secret) || k.Hash == secret {
		t.Fatal("в записи лежит сам ключ")
	}
	s := NewStore(k)
	got, err := s.Lookup(secret)
	if err != nil || got.ID != "k1" || got.Principal().Tenant != "red" {
		t.Fatalf("Lookup = %+v, %v", got, err)
	}
	for _, bad := range []string{"", secret[:len(secret)-1], strings.ToUpper(secret), "Bearer " + secret} {
		if _, err := s.Lookup(bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("Lookup(%q) = %v", bad, err)
		}
	}
	other, _ := Generate("k2", "red", nil, 1)
	if secret == other {
		t.Fatal("два одинаковых ключа")
	}
}

func TestLoadFile(t *testing.T) {
	_, a := Generate("a", "red", []string{"viewer"}, 1)
	_, b := Generate("b", "blue", []string{"admin"}, 1)
	path := filepath.Join(t.TempDir(), "keys.jsonl")
	f, _ := os.Create(path)
	for _, k := range []Key{a, b} {
		_ = json.NewEncoder(f).Encode(k) // как «gateway keygen >> keys.jsonl»
	}
	f.Close()
	s, err := LoadFile(path)
	if err != nil || len(s.byHash) != 2 {
		t.Fatalf("LoadFile: %v, %d ключей", err, len(s.byHash))
	}
	_ = os.WriteFile(path, []byte(`{"id":"x"}`), 0o600)
	if _, err := LoadFile(path); err == nil {
		t.Fatal("запись без team и hash принята")
	}
}
