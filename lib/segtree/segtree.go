// Package segtree is a segment tree over any monoid: a type with an associative
// operation and an identity element.
//
// Port of AtCoder Library's segtree.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/segtree.hpp
package segtree

// Tree holds an array of n values and the products of its ranges.
type Tree[S any] struct {
	n, size int // size is the smallest power of two that is at least n
	// data[size+i] is the i-th value and data[k] = op(data[2k], data[2k+1]).
	data []S
	op   func(S, S) S
	e    S
}

// New returns a Tree of n copies of the identity e. The operation op must be
// associative; it does not need to be commutative.
func New[S any](n int, op func(S, S) S, e S) *Tree[S] {
	values := make([]S, n)
	for i := range values {
		values[i] = e
	}
	return From(values, op, e)
}

// From returns a Tree of a copy of values in O(n) time.
func From[S any](values []S, op func(S, S) S, e S) *Tree[S] {
	n, size := len(values), 1
	for size < n {
		size *= 2
	}
	t := &Tree[S]{n: n, size: size, data: make([]S, 2*size), op: op, e: e}
	for i := range t.data {
		t.data[i] = e
	}
	copy(t.data[size:], values)
	for k := size - 1; k >= 1; k-- {
		t.update(k)
	}
	return t
}

func (t *Tree[S]) update(k int) {
	t.data[k] = t.op(t.data[2*k], t.data[2*k+1])
}

// Set replaces the p-th value in O(log n) time.
func (t *Tree[S]) Set(p int, x S) {
	p = t.leaf(p)
	t.data[p] = x
	for p > 1 {
		p /= 2
		t.update(p)
	}
}

// Get returns the p-th value.
func (t *Tree[S]) Get(p int) S {
	return t.data[t.leaf(p)]
}

func (t *Tree[S]) leaf(p int) int {
	if p < 0 || p >= t.n {
		panic("segtree: index is out of range")
	}
	return t.size + p
}

// Prod returns the product of the values in the half-open range [l, r), in
// O(log n) time. The product of an empty range is the identity.
func (t *Tree[S]) Prod(l, r int) S {
	if l < 0 || l > r || r > t.n {
		panic("segtree: range is out of bounds")
	}
	left, right := t.e, t.e
	for l, r = l+t.size, r+t.size; l < r; l, r = l/2, r/2 {
		if l&1 == 1 {
			left = t.op(left, t.data[l])
			l++
		}
		if r&1 == 1 {
			r--
			right = t.op(t.data[r], right)
		}
	}
	return t.op(left, right)
}

// AllProd returns the product of all values in O(1) time.
func (t *Tree[S]) AllProd() S {
	return t.data[1]
}

// MaxRight returns the largest r such that f(Prod(l, r)) is true, in O(log n)
// time. f(identity) must be true, and f must not become true again as r grows.
func (t *Tree[S]) MaxRight(l int, f func(S) bool) int {
	if l < 0 || l > t.n || !f(t.e) {
		panic("segtree: invalid argument of MaxRight")
	}
	if l == t.n {
		return t.n
	}
	l += t.size
	sum := t.e
	for {
		for l%2 == 0 {
			l /= 2
		}
		if !f(t.op(sum, t.data[l])) {
			for l < t.size {
				l *= 2
				if next := t.op(sum, t.data[l]); f(next) {
					sum = next
					l++
				}
			}
			return l - t.size
		}
		sum = t.op(sum, t.data[l])
		l++
		if l&-l == l {
			return t.n
		}
	}
}

// MinLeft returns the smallest l such that f(Prod(l, r)) is true, in O(log n)
// time. f(identity) must be true, and f must not become true again as l shrinks.
func (t *Tree[S]) MinLeft(r int, f func(S) bool) int {
	if r < 0 || r > t.n || !f(t.e) {
		panic("segtree: invalid argument of MinLeft")
	}
	if r == 0 {
		return 0
	}
	r += t.size
	sum := t.e
	for {
		r--
		for r > 1 && r%2 == 1 {
			r /= 2
		}
		if !f(t.op(t.data[r], sum)) {
			for r < t.size {
				r = 2*r + 1
				if next := t.op(t.data[r], sum); f(next) {
					sum = next
					r--
				}
			}
			return r + 1 - t.size
		}
		sum = t.op(t.data[r], sum)
		if r&-r == r {
			return 0
		}
	}
}
