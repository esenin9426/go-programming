// Package validip — LeetCode 468. Validate IP Address.
//
// Вернуть "IPv4", "IPv6" или "Neither". Две версии: разбор вручную (так
// ждут на собеседовании) и через net/netip (так пишут в продакшене).
package validip

import (
	"net/netip"
	"strings"
)

// ValidIPAddress — ручной разбор по правилам задачи.
func ValidIPAddress(q string) string {
	switch {
	case strings.Count(q, ".") == 3 && isV4(q):
		return "IPv4"
	case strings.Count(q, ":") == 7 && isV6(q):
		return "IPv6"
	}
	return "Neither"
}

func isV4(q string) bool {
	for part := range strings.SplitSeq(q, ".") {
		if len(part) == 0 || len(part) > 3 || (len(part) > 1 && part[0] == '0') {
			return false // пусто, слишком длинно или ведущий ноль ("01")
		}
		n := 0
		for i := 0; i < len(part); i++ {
			c := part[i]
			if c < '0' || c > '9' {
				return false
			}
			n = n*10 + int(c-'0')
		}
		if n > 255 {
			return false
		}
	}
	return true
}

func isV6(q string) bool {
	for part := range strings.SplitSeq(q, ":") {
		if len(part) == 0 || len(part) > 4 {
			return false // в задаче сокращение "::" запрещено
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F') {
				return false
			}
		}
	}
	return true
}

// Kind — как ответить на тот же вопрос в реальном коде: net/netip понимает
// все формы адресов, включая "::1" и "::ffff:1.2.3.4". Правила LeetCode
// строже (запрещают "::"), поэтому результаты на таких адресах различаются.
func Kind(s string) string {
	addr, err := netip.ParseAddr(s)
	switch {
	case err != nil:
		return "Neither"
	case addr.Is4():
		return "IPv4"
	default:
		return "IPv6"
	}
}
