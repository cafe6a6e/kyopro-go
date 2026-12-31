// Package lazysegtree is a segment tree that can apply a map to every value of
// a range, using lazy propagation.
//
// Port of AtCoder Library's lazysegtree.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/lazysegtree.hpp
package lazysegtree

import "math/bits"

// Monoid describes the values S and the maps F that act on them.
type Monoid[S, F any] struct {
	Op func(S, S) S // associative operation on values
	E  S            // identity of Op

	// Mapping returns f(x). It must satisfy
	// f(Op(x, y)) == Op(f(x), f(y)).
	Mapping func(f F, x S) S
	// Composition returns the map "g, then f".
	Composition func(f, g F) F
	ID          F // identity map
}

// Tree holds an array of n values.
type Tree[S, F any] struct {
	m         Monoid[S, F]
	n         int
	size, log int // size == 1<<log is the smallest power of two >= n
	data      []S // data[size+i] is the i-th value
	lazy      []F // lazy[k] is not yet applied to the children of k
}

// New returns a Tree of n copies of the identity m.E.
func New[S, F any](n int, m Monoid[S, F]) *Tree[S, F] {
	values := make([]S, n)
	for i := range values {
		values[i] = m.E
	}
	return From(values, m)
}

// From returns a Tree of a copy of values in O(n) time.
func From[S, F any](values []S, m Monoid[S, F]) *Tree[S, F] {
	n, size, log := len(values), 1, 0
	for size < n {
		size, log = size*2, log+1
	}
	t := &Tree[S, F]{m: m, n: n, size: size, log: log, data: make([]S, 2*size), lazy: make([]F, size)}
	for i := range t.data {
		t.data[i] = m.E
	}
	for i := range t.lazy {
		t.lazy[i] = m.ID
	}
	copy(t.data[size:], values)
	for k := size - 1; k >= 1; k-- {
		t.update(k)
	}
	return t
}

func (t *Tree[S, F]) update(k int) {
	t.data[k] = t.m.Op(t.data[2*k], t.data[2*k+1])
}

// allApply applies f to the whole subtree of k.
func (t *Tree[S, F]) allApply(k int, f F) {
	t.data[k] = t.m.Mapping(f, t.data[k])
	if k < t.size {
		t.lazy[k] = t.m.Composition(f, t.lazy[k])
	}
}

// push hands the pending map of k down to its children.
func (t *Tree[S, F]) push(k int) {
	t.allApply(2*k, t.lazy[k])
	t.allApply(2*k+1, t.lazy[k])
	t.lazy[k] = t.m.ID
}

// pushBounds pushes the pending maps above the boundaries of the leaf range
// [l, r).
func (t *Tree[S, F]) pushBounds(l, r int) {
	for i := t.log; i >= 1; i-- {
		if (l>>i)<<i != l {
			t.push(l >> i)
		}
		if (r>>i)<<i != r {
			t.push((r - 1) >> i)
		}
	}
}

// leaf pushes down to the p-th value and returns its node.
func (t *Tree[S, F]) leaf(p int) int {
	if p < 0 || p >= t.n {
		panic("lazysegtree: index is out of range")
	}
	p += t.size
	for i := t.log; i >= 1; i-- {
		t.push(p >> i)
	}
	return p
}

func (t *Tree[S, F]) checkRange(l, r int) {
	if l < 0 || l > r || r > t.n {
		panic("lazysegtree: range is out of bounds")
	}
}

// Set replaces the p-th value in O(log n) time.
func (t *Tree[S, F]) Set(p int, x S) {
	p = t.leaf(p)
	t.data[p] = x
	for i := 1; i <= t.log; i++ {
		t.update(p >> i)
	}
}

// Get returns the p-th value.
func (t *Tree[S, F]) Get(p int) S {
	p = t.leaf(p)
	return t.data[p]
}

// Prod returns the product of the values in the half-open range [l, r), in
// O(log n) time. The product of an empty range is the identity.
func (t *Tree[S, F]) Prod(l, r int) S {
	t.checkRange(l, r)
	if l == r {
		return t.m.E
	}
	l, r = l+t.size, r+t.size
	t.pushBounds(l, r)
	left, right := t.m.E, t.m.E
	for ; l < r; l, r = l/2, r/2 {
		if l&1 == 1 {
			left = t.m.Op(left, t.data[l])
			l++
		}
		if r&1 == 1 {
			r--
			right = t.m.Op(t.data[r], right)
		}
	}
	return t.m.Op(left, right)
}

// AllProd returns the product of all values in O(1) time.
func (t *Tree[S, F]) AllProd() S {
	return t.data[1]
}

// Apply replaces the p-th value x with f(x) in O(log n) time.
func (t *Tree[S, F]) Apply(p int, f F) {
	p = t.leaf(p)
	t.data[p] = t.m.Mapping(f, t.data[p])
	for i := 1; i <= t.log; i++ {
		t.update(p >> i)
	}
}

// ApplyRange applies f to every value in [l, r) in O(log n) time.
func (t *Tree[S, F]) ApplyRange(l, r int, f F) {
	t.checkRange(l, r)
	if l == r {
		return
	}
	l, r = l+t.size, r+t.size
	t.pushBounds(l, r)
	for a, b := l, r; a < b; a, b = a/2, b/2 {
		if a&1 == 1 {
			t.allApply(a, f)
			a++
		}
		if b&1 == 1 {
			b--
			t.allApply(b, f)
		}
	}
	for i := 1; i <= t.log; i++ {
		if (l>>i)<<i != l {
			t.update(l >> i)
		}
		if (r>>i)<<i != r {
			t.update((r - 1) >> i)
		}
	}
}

// MaxRight returns the largest r such that g(Prod(l, r)) is true, in O(log n)
// time. g(identity) must be true, and g must not become true again as r grows.
func (t *Tree[S, F]) MaxRight(l int, g func(S) bool) int {
	if l < 0 || l > t.n || !g(t.m.E) {
		panic("lazysegtree: invalid argument of MaxRight")
	}
	if l == t.n {
		return t.n
	}
	l += t.size
	for i := t.log; i >= 1; i-- {
		t.push(l >> i)
	}
	sum := t.m.E
	for {
		l >>= bits.TrailingZeros(uint(l))
		if !g(t.m.Op(sum, t.data[l])) {
			for l < t.size {
				t.push(l)
				l *= 2
				if next := t.m.Op(sum, t.data[l]); g(next) {
					sum = next
					l++
				}
			}
			return l - t.size
		}
		sum = t.m.Op(sum, t.data[l])
		l++
		if l&-l == l {
			return t.n
		}
	}
}

// MinLeft returns the smallest l such that g(Prod(l, r)) is true, in O(log n)
// time. g(identity) must be true, and g must not become true again as l shrinks.
func (t *Tree[S, F]) MinLeft(r int, g func(S) bool) int {
	if r < 0 || r > t.n || !g(t.m.E) {
		panic("lazysegtree: invalid argument of MinLeft")
	}
	if r == 0 {
		return 0
	}
	r += t.size
	for i := t.log; i >= 1; i-- {
		t.push((r - 1) >> i)
	}
	sum := t.m.E
	for {
		r--
		for r > 1 && r%2 == 1 {
			r /= 2
		}
		if !g(t.m.Op(t.data[r], sum)) {
			for r < t.size {
				t.push(r)
				r = 2*r + 1
				if next := t.m.Op(t.data[r], sum); g(next) {
					sum = next
					r--
				}
			}
			return r + 1 - t.size
		}
		sum = t.m.Op(t.data[r], sum)
		if r&-r == r {
			return 0
		}
	}
}
