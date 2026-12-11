// Package jwt — минимальная реализация JWT с HS256 на стандартной
// библиотеке, чтобы понять устройство токена и типичные уязвимости.
// В продакшене берите проверенную библиотеку (github.com/golang-jwt/jwt/v5),
// но проверяйте в ней то же, что здесь.
//
// Токен — три части в base64url через точку: заголовок, данные (claims),
// подпись HMAC-SHA256 от «заголовок.данные». Данные НЕ шифруются: их может
// прочитать любой. Подпись лишь гарантирует, что их не меняли.
package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	Subject   string `json:"sub"`
	Issuer    string `json:"iss,omitempty"`
	Audience  string `json:"aud,omitempty"`
	ExpiresAt int64  `json:"exp"`
	NotBefore int64  `json:"nbf,omitempty"`
	IssuedAt  int64  `json:"iat"`
	Role      string `json:"role,omitempty"`
}

var (
	ErrMalformed     = errors.New("jwt: некорректный токен")
	ErrAlgorithm     = errors.New("jwt: недопустимый алгоритм")
	ErrSignature     = errors.New("jwt: неверная подпись")
	ErrExpired       = errors.New("jwt: срок действия истёк")
	ErrNotYetValid   = errors.New("jwt: токен ещё не действует")
	ErrWrongAudience = errors.New("jwt: токен выпущен для другого сервиса")
)

var b64 = base64.RawURLEncoding

// header фиксирован: алгоритм выбираем мы, а не токен.
var header = b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

func Sign(c Claims, key []byte) (string, error) {
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	unsigned := header + "." + b64.EncodeToString(payload)
	return unsigned + "." + b64.EncodeToString(mac(unsigned, key)), nil
}

func mac(s string, key []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return h.Sum(nil)
}

// Verifier проверяет токены. Leeway — допуск на расхождение часов серверов.
type Verifier struct {
	Key      []byte
	Audience string
	Leeway   time.Duration
	Now      func() time.Time
}

func (v Verifier) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrMalformed
	}
	// 1. Алгоритм. Классическая атака — заголовок {"alg":"none"} и пустая
	// подпись: уязвимые библиотеки принимали такой токен как подписанный.
	// Поэтому алгоритм проверяется против ожидаемого, а не берётся из токена.
	hdr, err := b64.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var h struct{ Alg string }
	if json.Unmarshal(hdr, &h) != nil {
		return Claims{}, ErrMalformed
	}
	if h.Alg != "HS256" {
		return Claims{}, ErrAlgorithm
	}
	// 2. Подпись — до разбора данных и сравнением за постоянное время.
	sig, err := b64.DecodeString(parts[2])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	if !hmac.Equal(sig, mac(parts[0]+"."+parts[1], v.Key)) {
		return Claims{}, ErrSignature
	}
	// 3. Данные и сроки.
	payload, err := b64.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var c Claims
	if json.Unmarshal(payload, &c) != nil {
		return Claims{}, ErrMalformed
	}
	now := time.Now
	if v.Now != nil {
		now = v.Now
	}
	t := now()
	if c.ExpiresAt == 0 || t.After(time.Unix(c.ExpiresAt, 0).Add(v.Leeway)) {
		return Claims{}, ErrExpired // токен без срока не принимаем вовсе
	}
	if c.NotBefore != 0 && t.Before(time.Unix(c.NotBefore, 0).Add(-v.Leeway)) {
		return Claims{}, ErrNotYetValid
	}
	// 4. Аудитория: токен от сервиса A не должен открывать сервис B, даже
	// если у них общий ключ.
	if v.Audience != "" && c.Audience != v.Audience {
		return Claims{}, ErrWrongAudience
	}
	return c, nil
}
