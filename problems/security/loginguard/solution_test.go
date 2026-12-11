package loginguard

import (
	"fmt"
	"testing"
	"time"
)

func TestLockout(t *testing.T) {
	now := time.Unix(0, 0)
	g := New(3, time.Minute, 5*time.Minute)
	g.Now = func() time.Time { return now }

	for range 2 {
		g.Failure("ann")
	}
	if ok, _ := g.Allowed("ann"); !ok {
		t.Fatal("2 ошибки из 3 — ещё можно")
	}
	g.Failure("ann")
	ok, wait := g.Allowed("ann")
	if ok || wait != 5*time.Minute {
		t.Fatal("после 3 ошибок — блокировка на 5 минут", ok, wait)
	}
	if ok, _ := g.Allowed("bob"); !ok {
		t.Fatal("блокировка одного ключа не касается другого")
	}
	now = now.Add(5 * time.Minute)
	if ok, _ := g.Allowed("ann"); !ok {
		t.Fatal("блокировка должна закончиться")
	}
}

func TestWindowResets(t *testing.T) {
	now := time.Unix(0, 0)
	g := New(3, time.Minute, time.Hour)
	g.Now = func() time.Time { return now }
	g.Failure("ann")
	g.Failure("ann")
	now = now.Add(2 * time.Minute) // окно прошло
	g.Failure("ann")
	if ok, _ := g.Allowed("ann"); !ok {
		t.Fatal("старые ошибки вне окна не считаются")
	}
}

func TestSuccessResets(t *testing.T) {
	g := New(2, time.Minute, time.Hour)
	g.Failure("ann")
	g.Success("ann")
	g.Failure("ann")
	if ok, _ := g.Allowed("ann"); !ok {
		t.Fatal("успешный вход сбрасывает счётчик")
	}
}

func TestMemoryBounded(t *testing.T) {
	now := time.Unix(0, 0)
	g := New(5, time.Minute, time.Minute)
	g.Now = func() time.Time { return now }
	for i := range 20_000 {
		if i == 10_000 {
			now = now.Add(time.Hour)
		}
		g.Failure(fmt.Sprint("user", i))
	}
	if g.Len() > 10_001 {
		t.Fatalf("записей %d — память не ограничена", g.Len())
	}
}
