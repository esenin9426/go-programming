package covergate

import "fmt"

// go tool cover печатает процент с одним знаком после запятой.
func formatFloat(p float64) string { return fmt.Sprintf("%.1f", p) }
