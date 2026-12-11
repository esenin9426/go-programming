package authmanager

import (
	"fmt"
	"testing"
)

func TestExample(t *testing.T) {
	// Пример с LeetCode: ttl = 5
	m := Constructor(5)
	m.Renew("aaa", 1) // нет такого токена
	m.Generate("aaa", 2)
	if n := m.CountUnexpiredTokens(6); n != 1 {
		t.Fatal(n)
	}
	m.Generate("bbb", 7)
	m.Renew("aaa", 8) // aaa истёк в 7
	m.Renew("bbb", 10)
	if n := m.CountUnexpiredTokens(15); n != 0 {
		t.Fatal(n) // bbb истёк ровно в 15
	}
}

func TestCleanup(t *testing.T) {
	m := Constructor(1)
	for i := range 1000 {
		m.Generate(fmt.Sprint(i), i)
	}
	if len(m.expires) > 101 {
		t.Fatalf("истёкшие токены не чистятся: %d", len(m.expires))
	}
}
