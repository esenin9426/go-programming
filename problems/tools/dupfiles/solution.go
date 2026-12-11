// Package dupfiles — LeetCode 609. Find Duplicate File in System.
//
// Вход — строки вида "root/a 1.txt(abcd) 2.txt(efgh)": каталог и файлы с
// содержимым в скобках. Нужно вернуть группы путей к файлам с одинаковым
// содержимым. Решение — map «содержимое → пути», O(суммарной длины входа).
package dupfiles

import "strings"

func FindDuplicate(paths []string) [][]string {
	byContent := map[string][]string{}
	var order []string // порядок появления — чтобы ответ был детерминированным
	for _, p := range paths {
		parts := strings.Fields(p)
		dir := parts[0]
		for _, f := range parts[1:] {
			name, content, ok := strings.Cut(f, "(")
			if !ok {
				continue
			}
			content = strings.TrimSuffix(content, ")")
			if _, seen := byContent[content]; !seen {
				order = append(order, content)
			}
			byContent[content] = append(byContent[content], dir+"/"+name)
		}
	}
	var out [][]string
	for _, c := range order {
		if g := byContent[c]; len(g) > 1 {
			out = append(out, g)
		}
	}
	return out
}
