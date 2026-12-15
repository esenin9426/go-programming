// Package validparens — LeetCode 20. Valid Parentheses и тесты свойств.
//
// Стек открывающих скобок: закрывающая должна совпасть с вершиной, в конце
// стек пуст. Тест-примеры проверяют несколько входов, а тесты свойств
// (property-based) — правило для любого входа:
//
//   - строка, построенная по грамматике правильных скобок, всегда валидна;
//   - если из валидной непустой строки удалить один символ, она невалидна
//     (длина станет нечётной);
//   - Valid(s) верно тогда и только тогда, когда верно для s, обёрнутой в
//     пару скобок, и для s, повторённой дважды.
package validparens

func IsValid(s string) bool {
	pair := map[rune]rune{')': '(', ']': '[', '}': '{'}
	stack := make([]rune, 0, len(s))
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack = append(stack, r)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != pair[r] {
				return false
			}
			stack = stack[:len(stack)-1]
		default:
			return false
		}
	}
	return len(stack) == 0
}
