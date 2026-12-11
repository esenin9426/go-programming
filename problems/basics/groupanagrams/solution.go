// Package groupanagrams — LeetCode 49. Group Anagrams.
package groupanagrams

// GroupAnagrams группирует слова-анаграммы. Ключ map — массив [26]byte
// с количеством букв: массивы в Go сравнимы, поэтому годятся как ключ.
func GroupAnagrams(strs []string) [][]string {
	groups := make(map[[26]byte][]string)
	var order [][26]byte // сохраняем порядок появления групп
	for _, s := range strs {
		var key [26]byte
		for i := 0; i < len(s); i++ {
			key[s[i]-'a']++
		}
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], s)
	}
	res := make([][]string, 0, len(groups))
	for _, k := range order {
		res = append(res, groups[k])
	}
	return res
}
