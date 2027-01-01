// Package keys — ключи API платформы: выпуск, хранение только хэша,
// проверка за постоянное время.
package keys

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/esenin9426/go-programming/examples/security/authz"
)

// Prefix помогает сканерам секретов (GitHub push protection, gitleaks)
// узнать ключ платформы, если он утёк в код или логи.
const Prefix = "sk_live_"

// Key — запись о ключе. Самого ключа здесь нет: только хэш.
type Key struct {
	ID     string   `json:"id"`
	Team   string   `json:"team"`
	Roles  []string `json:"roles"`
	Scopes []string `json:"scopes,omitempty"`
	RPM    int      `json:"rpm"` // запросов в минуту
	Hash   string   `json:"hash"`
}

// Principal — субъект для пакета authz.
func (k Key) Principal() authz.Principal {
	return authz.Principal{ID: k.ID, Tenant: k.Team, Roles: k.Roles, Scopes: k.Scopes}
}

// Generate выпускает новый ключ: секрет показывают пользователю один раз,
// а в хранилище кладут Key с хэшем.
func Generate(id, team string, roles []string, rpm int) (secret string, k Key) {
	secret = Prefix + rand.Text() // 26 символов base32, 130 бит случайности
	return secret, Key{ID: id, Team: team, Roles: roles, RPM: rpm, Hash: Hash(secret)}
}

// Hash — SHA-256 достаточно: ключ случайный и длинный, перебор невозможен,
// а медленный Argon2 здесь только тормозил бы каждый запрос.
func Hash(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

var ErrInvalid = errors.New("keys: неверный ключ")

// Store — ключи в памяти. В продакшене — таблица api_keys в PostgreSQL;
// интерфейс у потребителя тот же: Lookup.
type Store struct {
	mu     sync.RWMutex
	byHash map[string]Key
}

func NewStore(ks ...Key) *Store {
	s := &Store{byHash: map[string]Key{}}
	for _, k := range ks {
		s.byHash[k.Hash] = k
	}
	return s
}

// LoadFile читает записи Key в формате JSON Lines — по одной на строку, как
// их печатает «gateway keygen»: новые ключи дописываются в конец файла.
// В Kubernetes файл приходит из Secret.
func LoadFile(path string) (*Store, error) {
	f, err := os.Open(path) //nolint:gosec // путь задаёт администратор в конфигурации
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var ks []Key
	dec := json.NewDecoder(f)
	for {
		var k Key
		err := dec.Decode(&k)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("keys: %s: запись %d: %w", path, len(ks)+1, err)
		}
		if k.ID == "" || k.Team == "" || len(k.Hash) != 64 {
			return nil, fmt.Errorf("keys: %s: запись %d: нужны id, team и hash", path, len(ks)+1)
		}
		ks = append(ks, k)
	}
	return NewStore(ks...), nil
}

// Lookup находит ключ по секрету из заголовка Authorization.
func (s *Store) Lookup(secret string) (Key, error) {
	if !strings.HasPrefix(secret, Prefix) {
		return Key{}, ErrInvalid
	}
	h := Hash(secret)
	s.mu.RLock()
	k, ok := s.byHash[h]
	s.mu.RUnlock()
	// Поиск в map по хэшу не раскрывает секрет через время ответа: время
	// зависит от хэша, а не от того, сколько символов ключа угадано.
	// Сравнение ниже — страховка на случай коллизии map.
	if !ok || subtle.ConstantTimeCompare([]byte(k.Hash), []byte(h)) != 1 {
		return Key{}, ErrInvalid
	}
	return k, nil
}
