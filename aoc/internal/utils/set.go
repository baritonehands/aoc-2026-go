package utils

import (
	"fmt"
	"iter"
	"maps"
	"slices"

	"github.com/BooleanCat/go-functional/v2/it"
)

type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	ret := Set[T]{}
	for _, item := range items {
		ret[item] = struct{}{}
	}
	return ret
}

func SeqSet[I iter.Seq[T], T comparable](iter I) Set[T] {
	return maps.Collect(it.Zip(iter, it.Repeat(struct{}{})))
}

func (s Set[T]) Add(value T) {
	s[value] = struct{}{}
}

func (s Set[T]) String() string {
	return fmt.Sprintf("%v", s.Values())
}

func (s Set[T]) Seq() iter.Seq[T] {
	return maps.Keys(s)
}

func (s Set[T]) Values() []T {
	return slices.Collect(s.Seq())
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (lhs Set[T]) Union(rhs Set[T]) Set[T] {
	var ret = make(map[T]struct{})
	maps.Copy(ret, lhs)
	maps.Copy(ret, rhs)
	return ret
}

func (lhs Set[T]) Difference(rhs Set[T]) Set[T] {
	var ret = make(map[T]struct{})
	for c, _ := range lhs {
		_, present := rhs[c]
		if !present {
			ret[c] = struct{}{}
		}
	}
	return ret
}

func (lhs Set[T]) Intersection(rhs Set[T]) Set[T] {
	var ret = make(map[T]struct{})
	for c, _ := range lhs {
		_, present := rhs[c]
		if present {
			ret[c] = struct{}{}
		}
	}
	return ret
}
