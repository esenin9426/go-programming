//go:build solution

package joinints

import (
	"strconv"
	"strings"
)

func JoinInts(nums []int, sep string) string {
	if len(nums) == 0 {
		return ""
	}
	var b strings.Builder
	// 20 байт хватает на любое int64 со знаком.
	b.Grow(len(nums)*20 + (len(nums)-1)*len(sep))
	var tmp [20]byte
	for i, n := range nums {
		if i > 0 {
			b.WriteString(sep)
		}
		b.Write(strconv.AppendInt(tmp[:0], int64(n), 10))
	}
	return b.String()
}
