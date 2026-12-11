// Package groupanagrams — LeetCode 49. Group Anagrams, две версии.
//
// Классическое решение сортирует буквы каждого слова и использует результат
// как ключ map: O(n·k log k) и несколько аллокаций на слово. Быстрее — ключ
// из счётчика букв: массив [26]byte сравним, поэтому сам может быть ключом
// map, без строк и сортировки: O(n·k) и ноль лишних аллокаций на ключ.
package groupanagrams

import (
	"slices"
)

// BySort — «очевидная» версия: ключ — отсортированные буквы.
func BySort(strs []string) [][]string {
	groups := map[string][]string{}
	for _, s := range strs {
		b := []byte(s) // аллокация 1: копия строки
		slices.Sort(b)
		key := string(b) // аллокация 2: обратно в строку
		groups[key] = append(groups[key], s)
	}
	out := make([][]string, 0, len(groups))
	for _, g := range groups {
		out = append(out, g)
	}
	return out
}

// ByCount — ключ — массив счётчиков. Массив — значение: хранится в map
// целиком, не требует аллокаций и сравнивается за одну операцию memequal.
// По условию задачи строки состоят из строчных латинских букв.
func ByCount(strs []string) [][]string {
	groups := make(map[[26]byte]int, len(strs)) // ключ → индекс группы в out
	out := make([][]string, 0, len(strs)/2)
	for _, s := range strs {
		var key [26]byte
		for i := 0; i < len(s); i++ {
			key[s[i]-'a']++
		}
		if idx, ok := groups[key]; ok {
			out[idx] = append(out[idx], s)
			continue
		}
		groups[key] = len(out)
		out = append(out, []string{s})
	}
	return out
}
