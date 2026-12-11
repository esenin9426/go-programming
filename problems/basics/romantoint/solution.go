// Package romantoint — LeetCode 13. Roman to Integer.
package romantoint

var value = [256]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}

// RomanToInt: если цифра меньше следующей — вычитаем (IV = 4), иначе прибавляем.
func RomanToInt(s string) int {
	total := 0
	for i := 0; i < len(s); i++ {
		v := value[s[i]]
		if i+1 < len(s) && v < value[s[i+1]] {
			total -= v
		} else {
			total += v
		}
	}
	return total
}
