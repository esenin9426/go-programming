// Package binarysearch — LeetCode 704. Binary Search, обобщённая версия.
package binarysearch

import "cmp"

// Search ищет target в отсортированном срезе любого упорядоченного типа.
// Возвращает индекс или -1.
func Search[T cmp.Ordered](nums []T, target T) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2 // без переполнения
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}
