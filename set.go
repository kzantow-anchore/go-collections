package collections

import (
	"iter"
	"slices"
)

type Set[T comparable] struct {
	values map[T]struct{}
}

// NewSet creates a new set and adds all the items
func NewSet[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	s.Add(items...)
	return s
}

// Add adds the items to the set
func (s *Set[T]) Add(items ...T) {
	if s.values == nil {
		s.values = make(map[T]struct{}, len(items))
	}
	for _, item := range items {
		(s.values)[item] = struct{}{}
	}
}

// Remove removes the items from the set
func (s *Set[T]) Remove(items ...T) {
	if s.values == nil {
		return
	}
	for _, item := range items {
		delete(s.values, item)
	}
}

// Contains returns true if the item is contained in the set
func (s *Set[T]) Contains(item T) bool {
	if s.values == nil {
		return false
	}
	_, ok := (s.values)[item]
	return ok
}

// Values returns an unsorted iterator
func (s *Set[T]) Values() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s == nil || len(s.values) == 0 {
			return
		}
		for item := range s.values {
			if !yield(item) {
				return
			}
		}
	}
}

// Sorted returns a sorted slice based on the comparator, e.g. s.Sorted(strings.Compare)
func (s *Set[T]) Sorted(comparator func(a, b T) int) []T {
	if s == nil || len(s.values) == 0 {
		return nil
	}
	items := make([]T, 0, len(s.values))
	for item := range s.values {
		items = append(items, item)
	}
	slices.SortFunc(items, comparator)
	return items
}

// Len returns the length of the set
func (s *Set[T]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.values)
}

// Subset returns a new set with a subset of the items in this set matching the filter
func (s *Set[T]) Subset(keep func(T) bool) Set[T] {
	if s == nil {
		return Set[T]{}
	}
	result := NewSet[T]()
	result.values = make(map[T]struct{})
	for item := range s.values {
		if keep(item) {
			result.values[item] = struct{}{}
		}
	}
	return result
}
