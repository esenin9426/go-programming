// Package compareversion — LeetCode 165. Compare Version Numbers и
// сравнение семантических версий (SemVer), по которым Go выбирает версии
// модулей.
//
// LeetCode: "1.01" и "1.001" равны (ведущие нули не важны), "1.0" и
// "1.0.0" равны (недостающие части — нули). Сравнение по числам, а не
// по строкам: "1.10" > "1.9".
//
// SemVer (vMAJOR.MINOR.PATCH[-PRERELEASE][+BUILD]) добавляет правила:
// предрелиз меньше релиза (v1.2.0-rc.1 < v1.2.0), части предрелиза
// сравниваются по одной — числовые как числа, остальные как строки, и
// числовая часть меньше буквенной; метаданные сборки (+...) не влияют.
package compareversion

import (
	"cmp"
	"strconv"
	"strings"
)

// CompareVersion — решение LeetCode 165: -1, 0 или 1.
func CompareVersion(v1, v2 string) int {
	a, b := strings.Split(v1, "."), strings.Split(v2, ".")
	for i := range max(len(a), len(b)) {
		var x, y int
		if i < len(a) {
			x, _ = strconv.Atoi(a[i])
		}
		if i < len(b) {
			y, _ = strconv.Atoi(b[i])
		}
		if c := cmp.Compare(x, y); c != 0 {
			return c
		}
	}
	return 0
}

// Semver — разобранная версия.
type Semver struct {
	Major, Minor, Patch int
	Pre                 []string
}

// Parse разбирает "v1.2.3-rc.1+build". Возвращает false для некорректной строки.
func Parse(s string) (Semver, bool) {
	s, ok := strings.CutPrefix(s, "v")
	if !ok {
		return Semver{}, false // в Go-модулях префикс v обязателен
	}
	s, _, _ = strings.Cut(s, "+")
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Semver{}, false
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || (len(p) > 1 && p[0] == '0') { // ведущие нули запрещены
			return Semver{}, false
		}
		nums[i] = n
	}
	v := Semver{Major: nums[0], Minor: nums[1], Patch: nums[2]}
	if hasPre {
		if pre == "" {
			return Semver{}, false
		}
		v.Pre = strings.Split(pre, ".")
	}
	return v, true
}

// Compare сравнивает две корректные версии SemVer.
func Compare(a, b Semver) int {
	if c := cmp.Or(cmp.Compare(a.Major, b.Major), cmp.Compare(a.Minor, b.Minor), cmp.Compare(a.Patch, b.Patch)); c != 0 {
		return c
	}
	switch {
	case len(a.Pre) == 0 && len(b.Pre) == 0:
		return 0
	case len(a.Pre) == 0:
		return 1 // релиз больше предрелиза
	case len(b.Pre) == 0:
		return -1
	}
	for i := range min(len(a.Pre), len(b.Pre)) {
		if c := comparePre(a.Pre[i], b.Pre[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a.Pre), len(b.Pre)) // rc.1 < rc.1.1
}

func comparePre(x, y string) int {
	nx, errx := strconv.Atoi(x)
	ny, erry := strconv.Atoi(y)
	switch {
	case errx == nil && erry == nil:
		return cmp.Compare(nx, ny)
	case errx == nil:
		return -1 // числовая часть меньше буквенной
	case erry == nil:
		return 1
	}
	return strings.Compare(x, y)
}
