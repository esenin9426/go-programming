package joinints

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func naive(nums []int, sep string) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = fmt.Sprint(n)
	}
	return strings.Join(parts, sep)
}

func TestJoinInts(t *testing.T) {
	for _, tc := range [][]int{nil, {7}, {1, -2, 3}, {0, math.MaxInt64, math.MinInt64}} {
		if got, want := JoinInts(tc, ", "), naive(tc, ", "); got != want {
			t.Fatalf("JoinInts(%v) = %q, want %q", tc, got, want)
		}
	}
	if got := JoinInts([]int{1, 2}, ""); got != "12" {
		t.Fatalf("пустой разделитель: %q", got)
	}
}

func TestAllocs(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i * 7919
	}
	if n := testing.AllocsPerRun(100, func() { _ = JoinInts(nums, ",") }); n > 1 {
		t.Fatalf("аллокаций на вызов: %.0f, нужно не больше 1", n)
	}
}

var nums = func() []int {
	s := make([]int, 1000)
	for i := range s {
		s[i] = i * 7919
	}
	return s
}()

func BenchmarkNaive(b *testing.B) {
	for b.Loop() {
		_ = naive(nums, ",")
	}
}

func BenchmarkJoinInts(b *testing.B) {
	for b.Loop() {
		_ = JoinInts(nums, ",")
	}
}
