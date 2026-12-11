// Package restoreip — LeetCode 93. Restore IP Addresses.
//
// Из строки цифр получить все корректные IPv4-адреса, расставив три точки.
// Перебор с возвратом (backtracking): у каждой из 4 частей 1–3 цифры, поэтому
// вариантов не больше 3^4 = 81 — время O(1) относительно входа.
package restoreip

import "strings"

func RestoreIPAddresses(s string) []string {
	var out []string
	parts := make([]string, 0, 4)
	var walk func(rest string)
	walk = func(rest string) {
		if len(parts) == 4 {
			if rest == "" {
				out = append(out, strings.Join(parts, "."))
			}
			return
		}
		// Отсечение: оставшимся частям нужно от 1 до 3 цифр каждой.
		left := 4 - len(parts)
		if len(rest) < left || len(rest) > 3*left {
			return
		}
		for n := 1; n <= 3 && n <= len(rest); n++ {
			p := rest[:n]
			if !validPart(p) {
				continue
			}
			parts = append(parts, p)
			walk(rest[n:])
			parts = parts[:len(parts)-1]
		}
	}
	walk(s)
	return out
}

func validPart(p string) bool {
	if len(p) > 1 && p[0] == '0' {
		return false
	}
	n := 0
	for i := 0; i < len(p); i++ {
		n = n*10 + int(p[i]-'0')
	}
	return n <= 255
}
