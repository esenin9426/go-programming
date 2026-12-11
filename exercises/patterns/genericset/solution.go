//go:build solution

package genericset

import (
	"iter"
	"maps"
)

type Set[T comparable] struct {
	m map[T]struct{}
}

func Of[T comparable](xs ...T) Set[T] {
	var s Set[T]
	for _, x := range xs {
		s.Add(x)
	}
	return s
}

func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

func (s Set[T]) Has(v T) bool { _, ok := s.m[v]; return ok } // чтение из nil map безопасно
func (s Set[T]) Len() int     { return len(s.m) }

func (s Set[T]) Union(o Set[T]) Set[T] {
	var out Set[T]
	for v := range s.m {
		out.Add(v)
	}
	for v := range o.m {
		out.Add(v)
	}
	return out
}

func (s Set[T]) Intersect(o Set[T]) Set[T] {
	small, big := s, o
	if small.Len() > big.Len() {
		small, big = big, small // перебираем меньшее
	}
	var out Set[T]
	for v := range small.m {
		if big.Has(v) {
			out.Add(v)
		}
	}
	return out
}

func (s Set[T]) All() iter.Seq[T] { return maps.Keys(s.m) }
