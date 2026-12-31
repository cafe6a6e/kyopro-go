// Package fenwick is a Fenwick tree (binary indexed tree): point additions and
// range sums over an array.
//
// Port of AtCoder Library's fenwicktree.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/fenwicktree.hpp
package fenwick

// Number is a type whose values can be summed. Integer sums wrap around on
// overflow, and a range sum is still correct if it fits in the type.
type Number interface {
	~int | ~int32 | ~int64 | ~uint | ~uint32 | ~uint64 | ~float64
}

// Tree holds an array of n values. Add and Sum take O(log n) time.
type Tree[T Number] struct {
	data []T
}

// New returns a Tree of n zeros.
func New[T Number](n int) *Tree[T] {
	return &Tree[T]{data: make([]T, n)}
}

// Add adds x to the p-th value. It panics unless 0 <= p < n.
func (t *Tree[T]) Add(p int, x T) {
	if p < 0 || p >= len(t.data) {
		panic("fenwick: index is out of range")
	}
	for p++; p <= len(t.data); p += p & -p {
		t.data[p-1] += x
	}
}

// Sum returns the sum of the values in the half-open range [l, r). It panics
// unless 0 <= l <= r <= n.
func (t *Tree[T]) Sum(l, r int) T {
	if l < 0 || l > r || r > len(t.data) {
		panic("fenwick: range is out of bounds")
	}
	return t.prefix(r) - t.prefix(l)
}

// prefix returns the sum of the first r values.
func (t *Tree[T]) prefix(r int) (s T) {
	for ; r > 0; r -= r & -r {
		s += t.data[r-1]
	}
	return s
}

// Additive is a type with its own addition and subtraction, such as modint.Int.
// Its zero value must be the zero of the addition, which must be commutative.
type Additive[T any] interface {
	Add(T) T
	Sub(T) T
}

// GroupTree is Tree for Additive values.
type GroupTree[T Additive[T]] struct {
	data []T
}

// NewGroup returns a GroupTree of n zeros.
func NewGroup[T Additive[T]](n int) *GroupTree[T] {
	return &GroupTree[T]{data: make([]T, n)}
}

// Add adds x to the p-th value. It panics unless 0 <= p < n.
func (t *GroupTree[T]) Add(p int, x T) {
	if p < 0 || p >= len(t.data) {
		panic("fenwick: index is out of range")
	}
	for p++; p <= len(t.data); p += p & -p {
		t.data[p-1] = t.data[p-1].Add(x)
	}
}

// Sum returns the sum of the values in the half-open range [l, r). It panics
// unless 0 <= l <= r <= n.
func (t *GroupTree[T]) Sum(l, r int) T {
	if l < 0 || l > r || r > len(t.data) {
		panic("fenwick: range is out of bounds")
	}
	return t.prefix(r).Sub(t.prefix(l))
}

// prefix returns the sum of the first r values.
func (t *GroupTree[T]) prefix(r int) (s T) {
	for ; r > 0; r -= r & -r {
		s = s.Add(t.data[r-1])
	}
	return s
}
