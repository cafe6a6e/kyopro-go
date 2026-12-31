package lazysegtree

import (
	"math/rand/v2"
	"testing"
)

const mod = 101

// seq is a polynomial hash of a sequence, so that the order matters.
type seq struct{ hash, pow, ones int }

type affine struct{ b, c int }

const base = 7

var monoid = Monoid[seq, affine]{
	Op: func(x, y seq) seq {
		return seq{(x.hash*y.pow + y.hash) % mod, x.pow * y.pow % mod, (x.ones*y.pow + y.ones) % mod}
	},
	E: seq{0, 1, 0},
	Mapping: func(f affine, x seq) seq {
		return seq{(f.b*x.hash + f.c*x.ones) % mod, x.pow, x.ones}
	},
	Composition: func(f, g affine) affine { return affine{f.b * g.b % mod, (f.b*g.c + f.c) % mod} },
	ID:          affine{1, 0},
}

func leaf(v int) seq { return seq{v, base, 1} }

func product(a []int) seq {
	s := monoid.E
	for _, v := range a {
		s = monoid.Op(s, leaf(v))
	}
	return s
}

func TestAgainstArray(t *testing.T) {
	for n := range 35 {
		array, values := make([]int, n), make([]seq, n)
		for i := range array {
			array[i] = rand.IntN(mod)
			values[i] = leaf(array[i])
		}
		tree := From(values, monoid)
		if New(n, monoid).AllProd() != monoid.E {
			t.Fatal("New must start with identities")
		}
		for range 400 {
			l := rand.IntN(n + 1)
			r := l + rand.IntN(n-l+1)
			f := affine{rand.IntN(mod), rand.IntN(mod)}
			op := rand.IntN(4)
			if n == 0 {
				op = 0
			}
			switch op {
			case 0:
				tree.ApplyRange(l, r, f)
				for i := l; i < r; i++ {
					array[i] = (f.b*array[i] + f.c) % mod
				}
			case 1:
				p := rand.IntN(n)
				tree.Apply(p, f)
				array[p] = (f.b*array[p] + f.c) % mod
			case 2:
				p := rand.IntN(n)
				array[p] = rand.IntN(mod)
				tree.Set(p, leaf(array[p]))
			case 3:
				p := rand.IntN(n)
				if tree.Get(p) != leaf(array[p]) {
					t.Fatal("Get")
				}
			}

			if got, want := tree.Prod(l, r), product(array[l:r]); got != want {
				t.Fatalf("n=%d: Prod(%d, %d) = %v, want %v", n, l, r, got, want)
			}
			if tree.AllProd() != product(array) {
				t.Fatal("AllProd")
			}

			// The number of elements is monotone: pow is base to its power.
			limit := rand.IntN(n + 1)
			ok := map[int]bool{}
			for k, p := 0, 1; k <= limit; k, p = k+1, p*base%mod {
				ok[p] = true
			}
			short := func(s seq) bool { return ok[s.pow] }
			if got, want := tree.MaxRight(l, short), min(n, l+limit); got != want {
				t.Fatalf("n=%d: MaxRight(%d) = %d, want %d", n, l, got, want)
			}
			if got, want := tree.MinLeft(r, short), max(0, r-limit); got != want {
				t.Fatalf("n=%d: MinLeft(%d) = %d, want %d", n, r, got, want)
			}
		}
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	tree := New(10, monoid)
	all := func(seq) bool { return true }
	for name, f := range map[string]func(){
		"Get(-1)":            func() { tree.Get(-1) },
		"Set(n, ...)":        func() { tree.Set(10, monoid.E) },
		"Prod(3, 2)":         func() { tree.Prod(3, 2) },
		"ApplyRange(0, n+1)": func() { tree.ApplyRange(0, 11, monoid.ID) },
		"Apply(n, ...)":      func() { tree.Apply(10, monoid.ID) },
		"MaxRight(n+1)":      func() { tree.MaxRight(11, all) },
		"MinLeft(-1)":        func() { tree.MinLeft(-1, all) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
}
