// Package modint is arithmetic modulo a number chosen by a type parameter:
//
//	type mint = modint.Int[modint.M1000000007]
//	x := modint.New[modint.M1000000007](10)
//	y := x.Mul(x).Add(x)
//
// Based on AtCoder Library's modint.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/modint.hpp
package modint

import (
	"math"
	"strconv"
)

// Modulus gives the modulus, which must be in [1, 1<<31).
type Modulus interface {
	Mod() uint32
}

// M998244353 is the modulus 998244353.
type M998244353 struct{}

// Mod returns 998244353.
func (M998244353) Mod() uint32 { return 998244353 }

// M1000000007 is the modulus 1000000007.
type M1000000007 struct{}

// Mod returns 1000000007.
func (M1000000007) Mod() uint32 { return 1000000007 }

var dynamicMod uint32 = 998244353

// Dynamic is the modulus set by SetMod, for a modulus read from the input.
type Dynamic struct{}

// Mod returns the current modulus.
func (Dynamic) Mod() uint32 { return dynamicMod }

// SetMod changes the modulus of Int[Dynamic]. Call it before making values:
// existing ones are not converted.
func SetMod(m int) {
	if m < 1 || m > math.MaxInt32 {
		panic("modint: modulus is out of range")
	}
	dynamicMod = uint32(m)
}

// Int is a residue modulo the modulus of M. The zero value is 0, and values can
// be compared with ==.
type Int[M Modulus] struct {
	v uint32 // in [0, mod)
}

func mod[M Modulus]() uint32 {
	var m M
	return m.Mod()
}

// New returns v modulo the modulus. v may be negative.
func New[M Modulus](v int) Int[M] {
	m := int(mod[M]())
	v %= m
	if v < 0 {
		v += m
	}
	return Int[M]{uint32(v)}
}

// Val returns the value in [0, mod).
func (a Int[M]) Val() int { return int(a.v) }

// String lets fmt print the value.
func (a Int[M]) String() string { return strconv.Itoa(int(a.v)) }

// Add returns a+b.
func (a Int[M]) Add(b Int[M]) Int[M] {
	v, m := a.v+b.v, mod[M]()
	if v >= m {
		v -= m
	}
	return Int[M]{v}
}

// Sub returns a-b.
func (a Int[M]) Sub(b Int[M]) Int[M] {
	v := a.v - b.v
	if a.v < b.v {
		v += mod[M]()
	}
	return Int[M]{v}
}

// Neg returns -a.
func (a Int[M]) Neg() Int[M] {
	return Int[M]{}.Sub(a)
}

// Mul returns a*b.
func (a Int[M]) Mul(b Int[M]) Int[M] {
	return Int[M]{uint32(uint64(a.v) * uint64(b.v) % uint64(mod[M]()))}
}

// Pow returns a to the power of n, which must not be negative.
func (a Int[M]) Pow(n int) Int[M] {
	if n < 0 {
		panic("modint: negative exponent")
	}
	r := New[M](1)
	for ; n > 0; n >>= 1 {
		if n&1 == 1 {
			r = r.Mul(a)
		}
		a = a.Mul(a)
	}
	return r
}

// Inv returns the inverse of a. It panics unless a and the modulus are coprime.
func (a Int[M]) Inv() Int[M] {
	// Extended Euclidean algorithm: x*a == g and y*a == h modulo m.
	g, h := int(a.v), int(mod[M]())
	x, y := 1, 0
	for h != 0 {
		q := g / h
		g, h = h, g-q*h
		x, y = y, x-q*y
	}
	if g != 1 {
		panic("modint: the value has no inverse")
	}
	return New[M](x)
}

// Div returns a/b. It panics unless b has an inverse.
func (a Int[M]) Div(b Int[M]) Int[M] {
	return a.Mul(b.Inv())
}
