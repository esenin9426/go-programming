//go:build solution

package coverage

import (
	"cmp"
	"slices"
)

type Drop struct {
	Package    string
	Base, Head float64
}

// Delta — насколько упало покрытие, в процентных пунктах.
func (d Drop) Delta() float64 { return d.Base - d.Head }

func Drops(base, head map[string]float64, tolerance float64) (drops []Drop, untested []string) {
	for pkg, h := range head {
		b, existed := base[pkg]
		switch {
		case !existed:
			if h == 0 {
				untested = append(untested, pkg)
			}
		case b-h > tolerance:
			drops = append(drops, Drop{Package: pkg, Base: b, Head: h})
		}
	}
	slices.SortFunc(drops, func(x, y Drop) int {
		if c := cmp.Compare(y.Delta(), x.Delta()); c != 0 {
			return c
		}
		return cmp.Compare(x.Package, y.Package)
	})
	slices.Sort(untested)
	return drops, untested
}
