// Package mathx has number theoretic functions: FloorSum, PowMod and InvMod.
//
// Port of AtCoder Library's math.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/math.hpp
package mathx

// FloorSum returns the sum of floor((a*i+b)/m) over 0 <= i < n
// in O(log m) time.
//
// It requires 0 <= n < 1<<32 and 1 <= m < 1<<32, and panics otherwise.
// a and b may be negative. The result wraps around if it overflows int.
func FloorSum(n, m, a, b int) int {
	if n < 0 || uint64(n) >= 1<<32 || m < 1 || uint64(m) >= 1<<32 {
		panic("mathx: FloorSum: n or m is out of range")
	}
	un, um := uint64(n), uint64(m)
	var ans uint64
	// Make a and b non-negative and take the difference out of the sum.
	ra, rb := a%m, b%m
	if ra < 0 {
		ra += m
	}
	if rb < 0 {
		rb += m
	}
	if a < 0 {
		ans -= un * (un - 1) / 2 * (uint64(ra-a) / um)
		a = ra
	}
	if b < 0 {
		ans -= un * (uint64(rb-b) / um)
		b = rb
	}
	return int(ans + floorSumUnsigned(un, um, uint64(a), uint64(b)))
}

// floorSumUnsigned counts the lattice points under a line, swapping the axes
// until none are left, like the Euclidean algorithm.
func floorSumUnsigned(n, m, a, b uint64) (ans uint64) {
	for {
		if a >= m {
			ans += n * (n - 1) / 2 * (a / m)
			a %= m
		}
		if b >= m {
			ans += n * (b / m)
			b %= m
		}
		yMax := a*n + b
		if yMax < m {
			return ans
		}
		n, b = yMax/m, yMax%m
		m, a = a, m
	}
}
