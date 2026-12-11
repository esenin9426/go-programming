// Package twosum — LeetCode 1. Two Sum.
package twosum

// TwoSum возвращает индексы двух чисел, сумма которых равна target.
// Один проход по срезу и map «значение → индекс»: O(n) по времени и памяти.
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return nil
}
