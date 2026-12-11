// Package simplifypath — LeetCode 71. Simplify Path.
//
// Привести абсолютный Unix-путь к каноническому виду: "/a/./b/../../c/" → "/c".
// Решение — стек каталогов, O(n). В реальном коде то же делает path.Clean
// (для путей ОС — filepath.Clean), но с одним отличием, см. тест.
package simplifypath

import "strings"

func SimplifyPath(p string) string {
	var stack []string
	for part := range strings.SplitSeq(p, "/") {
		switch part {
		case "", ".":
			// пустые части от "//" и текущий каталог — пропускаем
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1] // выше корня подняться нельзя
			}
		default:
			stack = append(stack, part) // в том числе "..." — это обычное имя
		}
	}
	return "/" + strings.Join(stack, "/")
}
