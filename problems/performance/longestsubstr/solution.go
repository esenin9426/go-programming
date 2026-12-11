// Package longestsubstr — LeetCode 3. Longest Substring Without Repeating
// Characters: скользящее окно, две версии хранения «где последний раз видели
// символ» — map и массив.
package longestsubstr

// WithMap — окно и map[byte]int. Каждое обращение к map — хэширование и поиск.
func WithMap(s string) int {
	last := map[byte]int{}
	best, start := 0, 0
	for i := 0; i < len(s); i++ {
		if j, ok := last[s[i]]; ok && j >= start {
			start = j + 1
		}
		last[s[i]] = i
		best = max(best, i-start+1)
	}
	return best
}

// WithArray — тот же алгоритм, но вместо map массив на все 256 значений байта:
// индекс — сам байт. Массив живёт на стеке, обращение — одна инструкция.
// Храним позицию+1, чтобы нулевое значение означало «не встречали».
func WithArray(s string) int {
	var last [256]int
	best, start := 0, 0
	for i := 0; i < len(s); i++ {
		if j := last[s[i]]; j > start {
			start = j
		}
		last[s[i]] = i + 1
		best = max(best, i-start+1)
	}
	return best
}
