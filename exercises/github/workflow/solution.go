//go:build solution

package workflow

import "maps"

type Axis struct {
	Name   string
	Values []string
}

type Matrix struct {
	Axes    []Axis
	Exclude []map[string]string
	Include []map[string]string
}

func Expand(m Matrix) []map[string]string {
	var out []map[string]string
	if len(m.Axes) > 0 {
		combos := []map[string]string{{}}
		for _, ax := range m.Axes {
			next := make([]map[string]string, 0, len(combos)*len(ax.Values))
			for _, c := range combos {
				for _, v := range ax.Values {
					n := maps.Clone(c)
					n[ax.Name] = v
					next = append(next, n)
				}
			}
			combos = next
		}
		for _, c := range combos {
			if !excluded(c, m.Exclude) {
				out = append(out, c)
			}
		}
	}
	for _, inc := range m.Include {
		out = append(out, maps.Clone(inc))
	}
	return out
}

func excluded(c map[string]string, rules []map[string]string) bool {
	for _, r := range rules {
		match := true
		for k, v := range r {
			if c[k] != v {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
