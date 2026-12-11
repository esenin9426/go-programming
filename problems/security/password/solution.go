// Package password — хранение паролей с Argon2id.
//
// Пароли не шифруют и не хэшируют быстрыми функциями (SHA-256, MD5): их
// перебирают миллиардами в секунду на видеокартах. Нужна медленная
// функция с солью, которая требует много памяти, — Argon2id
// (рекомендация OWASP) или bcrypt.
//
// Хэш хранится в стандартном формате PHC вместе с параметрами:
//
//	$argon2id$v=19$m=65536,t=2,p=1$<соль base64>$<хэш base64>
//
// Тогда параметры можно усилить позже: старые хэши проверяются со своими
// параметрами, а NeedsRehash подсказывает пересчитать хэш при входе.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Params — стоимость хэширования. Значения по умолчанию — из рекомендаций
// OWASP для Argon2id: 64 МБ памяти, 2 прохода (в продакшене подберите так,
// чтобы хэш занимал 50–250 мс на вашем сервере).
type Params struct {
	Memory  uint32 // КБ
	Time    uint32
	Threads uint8
}

var Default = Params{Memory: 64 * 1024, Time: 2, Threads: 1}

const (
	saltLen = 16
	keyLen  = 32
)

var ErrMalformed = errors.New("password: некорректный формат хэша")

func Hash(password string, p Params) (string, error) {
	salt := make([]byte, saltLen)
	rand.Read(salt) // crypto/rand: с Go 1.24 Read не возвращает ошибок
	key := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, keyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

func parse(encoded string) (Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	// ["", "argon2id", "v=19", "m=..,t=..,p=..", соль, хэш]
	if len(parts) != 6 || parts[1] != "argon2id" {
		return Params{}, nil, nil, ErrMalformed
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return Params{}, nil, nil, ErrMalformed
	}
	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Threads); err != nil {
		return Params{}, nil, nil, ErrMalformed
	}
	b64 := base64.RawStdEncoding
	salt, err1 := b64.DecodeString(parts[4])
	key, err2 := b64.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(key) == 0 {
		return Params{}, nil, nil, ErrMalformed
	}
	return p, salt, key, nil
}

// Verify сравнивает пароль с хэшем за постоянное время.
func Verify(password, encoded string) (bool, error) {
	p, salt, key, err := parse(encoded)
	if err != nil {
		return false, err
	}
	if len(key) > 1024 {
		return false, ErrMalformed
	}
	got := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, uint32(len(key))) //nolint:gosec // длина ограничена выше
	// Обычное == завершается на первом несовпавшем байте, и по времени
	// ответа можно подбирать хэш побайтно. ConstantTimeCompare — нет.
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

// NeedsRehash сообщает, что хэш посчитан со старыми (слабыми) параметрами.
func NeedsRehash(encoded string, want Params) bool {
	p, _, _, err := parse(encoded)
	return err != nil || p != want
}
