// Package orderedset is a set or multiset kept in order, like std::set and
// std::multiset of C++. It is a treap, so the operations take expected
// O(log n) time.
package orderedset

import (
	"cmp"
	"iter"
	"math/rand/v2"
)

type node[T any] struct {
	value       T
	priority    uint64 // a parent has a priority no smaller than its children
	count       int    // copies of value
	size        int    // copies in the subtree
	left, right *node[T]
}

func (n *node[T]) total() int {
	if n == nil {
		return 0
	}
	return n.size
}

func (n *node[T]) update() {
	n.size = n.left.total() + n.count + n.right.total()
}

// Set holds values in ascending order.
type Set[T any] struct {
	root    *node[T]
	compare func(a, b T) int
	multi   bool
}

// New returns an empty set, which keeps one copy of each value.
func New[T cmp.Ordered]() *Set[T] {
	return &Set[T]{compare: cmp.Compare[T]}
}

// NewMulti returns an empty multiset, which keeps every copy.
func NewMulti[T cmp.Ordered]() *Set[T] {
	return &Set[T]{compare: cmp.Compare[T], multi: true}
}

// NewFunc returns an empty set ordered by compare, which returns a negative
// number, zero or a positive number like cmp.Compare. Values comparing as zero
// are the same value; with multi, their copies are all the one added first.
func NewFunc[T any](compare func(a, b T) int, multi bool) *Set[T] {
	return &Set[T]{compare: compare, multi: multi}
}

// Len returns the number of values, counting copies.
func (s *Set[T]) Len() int {
	return s.root.total()
}

// Add inserts x and reports whether the set changed.
func (s *Set[T]) Add(x T) bool {
	var added bool
	s.root, added = s.add(s.root, x)
	return added
}

func (s *Set[T]) add(n *node[T], x T) (*node[T], bool) {
	if n == nil {
		return &node[T]{value: x, priority: rand.Uint64(), count: 1, size: 1}, true
	}
	var added bool
	switch c := s.compare(x, n.value); {
	case c < 0:
		n.left, added = s.add(n.left, x)
		if n.left.priority > n.priority {
			// Rotate right.
			l := n.left
			n.left, l.right = l.right, n
			n.update()
			n = l
		}
	case c > 0:
		n.right, added = s.add(n.right, x)
		if n.right.priority > n.priority {
			// Rotate left.
			r := n.right
			n.right, r.left = r.left, n
			n.update()
			n = r
		}
	case s.multi:
		n.count++
		added = true
	}
	n.update()
	return n, added
}

// Remove deletes one copy of x and reports whether there was one.
func (s *Set[T]) Remove(x T) bool {
	var removed bool
	s.root, removed = s.remove(s.root, x)
	return removed
}

func (s *Set[T]) remove(n *node[T], x T) (*node[T], bool) {
	if n == nil {
		return nil, false
	}
	var removed bool
	switch c := s.compare(x, n.value); {
	case c < 0:
		n.left, removed = s.remove(n.left, x)
	case c > 0:
		n.right, removed = s.remove(n.right, x)
	case n.count > 1:
		n.count--
		removed = true
	default:
		return merge(n.left, n.right), true
	}
	n.update()
	return n, removed
}

// merge joins two treaps, every value of a being smaller than those of b.
func merge[T any](a, b *node[T]) *node[T] {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.priority > b.priority:
		a.right = merge(a.right, b)
		a.update()
		return a
	default:
		b.left = merge(a, b.left)
		b.update()
		return b
	}
}

// Count returns the number of copies of x.
func (s *Set[T]) Count(x T) int {
	for n := s.root; n != nil; {
		switch c := s.compare(x, n.value); {
		case c < 0:
			n = n.left
		case c > 0:
			n = n.right
		default:
			return n.count
		}
	}
	return 0
}

// Contains reports whether x is in the set.
func (s *Set[T]) Contains(x T) bool {
	return s.Count(x) > 0
}

// Min returns the smallest value, or ok=false if the set is empty.
func (s *Set[T]) Min() (value T, ok bool) {
	return s.At(0)
}

// Max returns the largest value, or ok=false if the set is empty.
func (s *Set[T]) Max() (value T, ok bool) {
	return s.At(s.Len() - 1)
}

// Ceil returns the smallest value >= x.
func (s *Set[T]) Ceil(x T) (value T, ok bool) {
	return s.above(x, true)
}

// Higher returns the smallest value > x.
func (s *Set[T]) Higher(x T) (value T, ok bool) {
	return s.above(x, false)
}

// Floor returns the largest value <= x.
func (s *Set[T]) Floor(x T) (value T, ok bool) {
	return s.below(x, true)
}

// Lower returns the largest value < x.
func (s *Set[T]) Lower(x T) (value T, ok bool) {
	return s.below(x, false)
}

func (s *Set[T]) above(x T, orEqual bool) (value T, ok bool) {
	for n := s.root; n != nil; {
		if c := s.compare(n.value, x); c > 0 || c == 0 && orEqual {
			value, ok = n.value, true
			n = n.left
		} else {
			n = n.right
		}
	}
	return value, ok
}

func (s *Set[T]) below(x T, orEqual bool) (value T, ok bool) {
	for n := s.root; n != nil; {
		if c := s.compare(n.value, x); c < 0 || c == 0 && orEqual {
			value, ok = n.value, true
			n = n.right
		} else {
			n = n.left
		}
	}
	return value, ok
}

// At returns the k-th smallest value, counted from 0 with copies.
func (s *Set[T]) At(k int) (value T, ok bool) {
	if k < 0 || k >= s.Len() {
		return value, false
	}
	for n := s.root; ; {
		switch before := n.left.total(); {
		case k < before:
			n = n.left
		case k < before+n.count:
			return n.value, true
		default:
			k -= before + n.count
			n = n.right
		}
	}
}

// Rank returns the number of values < x, counting copies.
func (s *Set[T]) Rank(x T) int {
	rank := 0
	for n := s.root; n != nil; {
		if s.compare(n.value, x) < 0 {
			rank += n.left.total() + n.count
			n = n.right
		} else {
			n = n.left
		}
	}
	return rank
}

// All iterates over the values in ascending order, copies included. The set must
// not be changed during the iteration.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		var walk func(*node[T]) bool
		walk = func(n *node[T]) bool {
			if n == nil {
				return true
			}
			if !walk(n.left) {
				return false
			}
			for range n.count {
				if !yield(n.value) {
					return false
				}
			}
			return walk(n.right)
		}
		walk(s.root)
	}
}
