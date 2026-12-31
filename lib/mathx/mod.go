package mathx

import "math/bits"

// PowMod returns x to the power of n modulo m, in [0, m), in O(log n) time.
// x may be negative. It requires 0 <= n and 1 <= m, and panics otherwise.
func PowMod(x, n, m int) int {
	if n < 0 || m < 1 {
		panic("mathx: PowMod: n or m is out of range")
	}
	// The product of two residues can exceed 64 bits.
	mul := func(a, b uint64) uint64 {
		hi, lo := bits.Mul64(a, b)
		return bits.Rem64(hi, lo, uint64(m))
	}
	base, result := uint64(safeMod(x, m)), uint64(1%m)
	for ; n > 0; n >>= 1 {
		if n&1 == 1 {
			result = mul(result, base)
		}
		base = mul(base, base)
	}
	return int(result)
}

// InvMod returns y in [0, m) with x*y == 1 modulo m, in O(log m) time.
// It requires 1 <= m and that x and m are coprime, and panics otherwise.
// m need not be a prime.
func InvMod(x, m int) int {
	if m < 1 {
		panic("mathx: InvMod: m is out of range")
	}
	// Extended Euclidean algorithm: s*x == a and t*x == b modulo m.
	a, b := m, safeMod(x, m)
	s, t := 0, 1
	for b != 0 {
		q := a / b
		a, b = b, a-q*b
		s, t = t, s-q*t
	}
	if a != 1 {
		panic("mathx: InvMod: x and m are not coprime")
	}
	return safeMod(s, m)
}

// safeMod returns x modulo m in [0, m).
func safeMod(x, m int) int {
	x %= m
	if x < 0 {
		x += m
	}
	return x
}
