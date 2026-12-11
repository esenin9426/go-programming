package lrucache

import "testing"

func TestLRU(t *testing.T) {
	c := Constructor(2)
	c.Put(1, 1)
	c.Put(2, 2)
	if c.Get(1) != 1 {
		t.Fatal("want 1")
	}
	c.Put(3, 3) // вытесняет ключ 2
	if c.Get(2) != -1 {
		t.Fatal("key 2 should be evicted")
	}
	c.Put(4, 4) // вытесняет ключ 1
	if c.Get(1) != -1 || c.Get(3) != 3 || c.Get(4) != 4 {
		t.Fatal("unexpected state")
	}
}
