package queuestacks

import "testing"

func TestQueue(t *testing.T) {
	var q Queue[int]
	q.Push(1)
	q.Push(2)
	if v, _ := q.Peek(); v != 1 {
		t.Fatal("peek", v)
	}
	if v, _ := q.Pop(); v != 1 {
		t.Fatal("pop", v)
	}
	q.Push(3)
	for _, want := range []int{2, 3} {
		if v, ok := q.Pop(); !ok || v != want {
			t.Fatal(v, ok)
		}
	}
	if !q.Empty() {
		t.Fatal("должна быть пустой")
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop из пустой очереди")
	}
}

func TestQueueStrings(t *testing.T) {
	var q Queue[string]
	for _, s := range []string{"a", "b", "c"} {
		q.Push(s)
	}
	if q.Len() != 3 {
		t.Fatal(q.Len())
	}
	if v, _ := q.Pop(); v != "a" {
		t.Fatal(v)
	}
}

func BenchmarkQueue(b *testing.B) {
	var q Queue[int]
	for b.Loop() {
		q.Push(1)
		q.Push(2)
		q.Pop()
		q.Pop()
	}
}
