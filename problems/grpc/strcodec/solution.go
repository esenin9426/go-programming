// Package strcodec — LeetCode 271. Encode and Decode Strings.
//
// Список строк нужно превратить в одну строку и обратно, причём строки могут
// содержать любые символы, включая любой разделитель. Решение — префикс
// длины, как в gRPC: перед каждым сообщением в HTTP/2-потоке идут 5 байтов
// (флаг сжатия и длина), а не разделитель.
package strcodec

import (
	"errors"
	"strconv"
	"strings"
)

var ErrCorrupt = errors.New("strcodec: повреждённые данные")

// Encode записывает каждую строку как «длина#строка».
func Encode(strs []string) string {
	var b strings.Builder
	for _, s := range strs {
		b.WriteString(strconv.Itoa(len(s)))
		b.WriteByte('#')
		b.WriteString(s)
	}
	return b.String()
}

// Decode разбирает результат Encode. Длина — в байтах, поэтому строки с
// кириллицей и эмодзи читаются верно.
func Decode(s string) ([]string, error) {
	out := []string{}
	for len(s) > 0 {
		head, rest, ok := strings.Cut(s, "#")
		if !ok {
			return nil, ErrCorrupt
		}
		n, err := strconv.Atoi(head)
		if err != nil || n < 0 || n > len(rest) || head != strconv.Itoa(n) {
			return nil, ErrCorrupt
		}
		out = append(out, rest[:n])
		s = rest[n:]
	}
	return out, nil
}
