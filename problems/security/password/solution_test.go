package password

import (
	"errors"
	"strings"
	"testing"
)

var fast = Params{Memory: 1024, Time: 1, Threads: 1} // для тестов: дёшево

func TestHashVerify(t *testing.T) {
	h, err := Hash("correct horse battery staple", fast)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=1024,t=1,p=1$") {
		t.Fatal(h)
	}
	if ok, err := Verify("correct horse battery staple", h); !ok || err != nil {
		t.Fatal("верный пароль не прошёл", err)
	}
	if ok, _ := Verify("Correct horse battery staple", h); ok {
		t.Fatal("неверный пароль прошёл")
	}
}

func TestSaltMakesHashesDifferent(t *testing.T) {
	a, _ := Hash("123456", fast)
	b, _ := Hash("123456", fast)
	if a == b {
		t.Fatal("одинаковые пароли дали одинаковый хэш — соли нет")
	}
}

func TestMalformed(t *testing.T) {
	for _, h := range []string{"", "plain", "$argon2i$v=19$m=1,t=1,p=1$AA$AA", "$argon2id$v=19$m=x$AA$AA", "$argon2id$v=19$m=1,t=1,p=1$!!$AA"} {
		if _, err := Verify("x", h); !errors.Is(err, ErrMalformed) {
			t.Errorf("%q: %v", h, err)
		}
	}
}

func TestNeedsRehash(t *testing.T) {
	h, _ := Hash("pw", fast)
	if NeedsRehash(h, fast) {
		t.Fatal("параметры совпадают")
	}
	if !NeedsRehash(h, Default) {
		t.Fatal("параметры слабее текущих — нужен пересчёт")
	}
}

func BenchmarkHashDefault(b *testing.B) {
	for b.Loop() {
		Hash("benchmark password", Default)
	}
}
