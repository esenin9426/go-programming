// Package reverselist — LeetCode 206. Reverse Linked List.
package reverselist

// ListNode — узел односвязного списка (как в LeetCode).
type ListNode struct {
	Val  int
	Next *ListNode
}

// ReverseList разворачивает список на месте, O(1) памяти.
func ReverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for head != nil {
		// Параллельное присваивание: правая часть вычисляется целиком до записи.
		head.Next, prev, head = prev, head, head.Next
	}
	return prev
}

// FromSlice и ToSlice — помощники для тестов.
func FromSlice(vals []int) *ListNode {
	var head *ListNode
	for i := len(vals) - 1; i >= 0; i-- {
		head = &ListNode{Val: vals[i], Next: head}
	}
	return head
}

func ToSlice(head *ListNode) []int {
	var out []int
	for ; head != nil; head = head.Next {
		out = append(out, head.Val)
	}
	return out
}
