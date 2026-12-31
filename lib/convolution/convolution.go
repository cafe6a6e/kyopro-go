// Package convolution computes convolutions modulo 998244353 with the number
// theoretic transform.
//
// Based on AtCoder Library's convolution.hpp (CC0), with a simpler radix-2
// transform:
// https://github.com/atcoder/ac-library/blob/master/atcoder/convolution.hpp
package convolution

// Mod is the prime 119*2^23+1.
const Mod = 998244353

const (
	primitiveRoot = 3
	maxLength     = 1 << 23
	// Below this length of the shorter input, the direct method is faster.
	naiveLimit = 60
)

// Convolve returns c of length len(a)+len(b)-1 where c[k] is the sum of
// a[i]*b[k-i] modulo Mod. The result is empty if a or b is empty.
// It takes O(n log n) time, and the length of c must be at most 1<<23.
func Convolve(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return []int{}
	}
	size := len(a) + len(b) - 1
	if size > maxLength {
		panic("convolution: result is too long")
	}
	c := make([]int, size)
	if min(len(a), len(b)) <= naiveLimit {
		y := residues(b, len(b))
		for i, x := range residues(a, len(a)) {
			for j, v := range y {
				c[i+j] = int((uint64(c[i+j]) + uint64(x)*uint64(v)) % Mod)
			}
		}
		return c
	}

	n := 1
	for n < size {
		n *= 2
	}
	x, y := residues(a, n), residues(b, n)
	roots := rootTable(n, primitiveRoot)
	forward(x, roots)
	forward(y, roots)
	scale := power(uint32(n), Mod-2) // 1/n
	for i := range x {
		x[i] = mul(mul(x[i], y[i]), scale)
	}
	backward(x, rootTable(n, power(primitiveRoot, Mod-2)))
	for i := range c {
		c[i] = int(x[i])
	}
	return c
}

// residues returns a modulo Mod, padded with zeros to length n.
func residues(a []int, n int) []uint32 {
	r := make([]uint32, n)
	for i, v := range a {
		v %= Mod
		if v < 0 {
			v += Mod
		}
		r[i] = uint32(v)
	}
	return r
}

func mul(a, b uint32) uint32 {
	return uint32(uint64(a) * uint64(b) % Mod)
}

func power(a uint32, e int) uint32 {
	r := uint32(1)
	for ; e > 0; e >>= 1 {
		if e&1 == 1 {
			r = mul(r, a)
		}
		a = mul(a, a)
	}
	return r
}

// rootTable returns the twiddle factors of every level: roots[h+i] is w^i,
// where w is a primitive 2h-th root of unity made from g.
func rootTable(n int, g uint32) []uint32 {
	roots := make([]uint32, n)
	for h := 1; h < n; h *= 2 {
		w := power(g, (Mod-1)/(2*h))
		r := uint32(1)
		for i := range h {
			roots[h+i] = r
			r = mul(r, w)
		}
	}
	return roots
}

// forward leaves the result in bit reversed order, which backward expects, so
// that no reordering is needed.
func forward(a, roots []uint32) {
	for h := len(a) / 2; h > 0; h /= 2 {
		for s := 0; s < len(a); s += 2 * h {
			lo, hi, w := a[s:s+h], a[s+h:s+2*h], roots[h:2*h]
			for i := range lo {
				u, v := lo[i], hi[i]
				lo[i] = (u + v) % Mod
				hi[i] = mul(u+Mod-v, w[i])
			}
		}
	}
}

func backward(a, roots []uint32) {
	for h := 1; h < len(a); h *= 2 {
		for s := 0; s < len(a); s += 2 * h {
			lo, hi, w := a[s:s+h], a[s+h:s+2*h], roots[h:2*h]
			for i := range lo {
				u, v := lo[i], mul(hi[i], w[i])
				lo[i] = (u + v) % Mod
				hi[i] = (u + Mod - v) % Mod
			}
		}
	}
}
