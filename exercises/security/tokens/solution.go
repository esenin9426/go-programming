//go:build solution

package tokens

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

type Store struct {
	Hashes map[string]string
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func NewKey() (key, hash string) {
	b := make([]byte, 32)
	rand.Read(b)
	key = "sk_" + base64.RawURLEncoding.EncodeToString(b)
	return key, hashKey(key)
}

func (s *Store) Check(key string) (string, bool) {
	if !strings.HasPrefix(key, "sk_") {
		return "", false
	}
	h := hashKey(key)
	// В базе поиск идёт по индексу (WHERE hash = $1). Здесь перебираем,
	// чтобы показать сравнение за постоянное время.
	for stored, owner := range s.Hashes {
		if subtle.ConstantTimeCompare([]byte(stored), []byte(h)) == 1 {
			return owner, true
		}
	}
	return "", false
}
