package jwt

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

var (
	key = []byte("секретный-ключ-минимум-32-байта!!")
	t0  = time.Unix(1_800_000_000, 0)
)

func verifier() Verifier {
	return Verifier{Key: key, Audience: "notes", Leeway: 30 * time.Second, Now: func() time.Time { return t0 }}
}

func token(t *testing.T, c Claims) string {
	s, err := Sign(c, key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func valid() Claims {
	return Claims{Subject: "ann", Audience: "notes", IssuedAt: t0.Unix(), ExpiresAt: t0.Add(15 * time.Minute).Unix()}
}

func TestRoundTrip(t *testing.T) {
	c, err := verifier().Verify(token(t, valid()))
	if err != nil || c.Subject != "ann" {
		t.Fatal(c, err)
	}
}

func TestAttacks(t *testing.T) {
	good := token(t, valid())
	parts := strings.Split(good, ".")
	b64 := base64.RawURLEncoding

	// Поменяли роль в данных, подпись старая.
	forged := strings.Replace(string(must(b64.DecodeString(parts[1]))), `"sub":"ann"`, `"sub":"admin"`, 1)
	tampered := parts[0] + "." + b64.EncodeToString([]byte(forged)) + "." + parts[2]

	none := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + parts[1] + "."

	other, _ := Sign(valid(), []byte("другой ключ"))

	expired := valid()
	expired.ExpiresAt = t0.Add(-time.Minute).Unix()

	noExp := valid()
	noExp.ExpiresAt = 0

	wrongAud := valid()
	wrongAud.Audience = "billing"

	future := valid()
	future.NotBefore = t0.Add(time.Hour).Unix()

	for name, tc := range map[string]struct {
		tok  string
		want error
	}{
		"подмена данных":   {tampered, ErrSignature},
		"alg none":         {none, ErrAlgorithm},
		"чужой ключ":       {other, ErrSignature},
		"истёк":            {token(t, expired), ErrExpired},
		"без срока":        {token(t, noExp), ErrExpired},
		"другая аудитория": {token(t, wrongAud), ErrWrongAudience},
		"ещё не действует": {token(t, future), ErrNotYetValid},
		"мусор":            {"abc", ErrMalformed},
	} {
		if _, err := verifier().Verify(tc.tok); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
}

func TestLeeway(t *testing.T) {
	c := valid()
	c.ExpiresAt = t0.Add(-10 * time.Second).Unix() // истёк 10 с назад, допуск 30 с
	if _, err := verifier().Verify(token(t, c)); err != nil {
		t.Fatal("в пределах допуска токен действителен", err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
