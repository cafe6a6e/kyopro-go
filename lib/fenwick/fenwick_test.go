package fenwick

import (
	"math"
	"math/rand/v2"
	"testing"

	"kyopro-go/lib/modint"
)

// The tree must agree with a plain array for every size and range.
func TestAgainstArray(t *testing.T) {
	for n := range 40 {
		tree, array := New[int](n), make([]int, n)
		for range 100 {
			if n > 0 {
				p, x := rand.IntN(n), rand.IntN(2001)-1000
				tree.Add(p, x)
				array[p] += x
			}
			l := rand.IntN(n + 1)
			r := l + rand.IntN(n-l+1)
			want := 0
			for _, v := range array[l:r] {
				want += v
			}
			if got := tree.Sum(l, r); got != want {
				t.Fatalf("n=%d: Sum(%d, %d) = %d, want %d", n, l, r, got, want)
			}
		}
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	tree := New[int](10)
	for name, f := range map[string]func(){
		"Add(-1)":     func() { tree.Add(-1, 1) },
		"Add(n)":      func() { tree.Add(10, 1) },
		"Sum(-1, 3)":  func() { tree.Sum(-1, 3) },
		"Sum(3, n+1)": func() { tree.Sum(3, 11) },
		"Sum(5, 3)":   func() { tree.Sum(5, 3) },
		"New(-1)":     func() { New[int](-1) },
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

// Sums wrap around, so a range sum that fits is exact.
func TestOverflow(t *testing.T) {
	tree := New[int32](10)
	tree.Add(3, math.MaxInt32)
	tree.Add(5, math.MinInt32)
	if tree.Sum(0, 10) != -1 || tree.Sum(3, 4) != math.MaxInt32 || tree.Sum(4, 10) != math.MinInt32 {
		t.Fatal(tree.Sum(0, 10), tree.Sum(3, 4), tree.Sum(4, 10))
	}
}

// The sums of a GroupTree of residues must agree with a plain array.
func TestGroupModint(t *testing.T) {
	type mint = modint.Int[modint.M998244353]
	value := modint.New[modint.M998244353]
	for n := range 40 {
		tree, array := NewGroup[mint](n), make([]int, n)
		for range 100 {
			if n > 0 {
				p, x := rand.IntN(n), rand.IntN(998244353)
				tree.Add(p, value(x))
				array[p] = (array[p] + x) % 998244353
			}
			l := rand.IntN(n + 1)
			r := l + rand.IntN(n-l+1)
			want := 0
			for _, v := range array[l:r] {
				want = (want + v) % 998244353
			}
			if got := tree.Sum(l, r); got != value(want) {
				t.Fatalf("n=%d: Sum(%d, %d) = %v, want %d", n, l, r, got, want)
			}
		}
	}
}

func TestGroupInvalid(t *testing.T) {
	tree := NewGroup[modint.Int[modint.M998244353]](10)
	for name, f := range map[string]func(){
		"Add(-1)":     func() { tree.Add(-1, modint.New[modint.M998244353](1)) },
		"Add(n)":      func() { tree.Add(10, modint.New[modint.M998244353](1)) },
		"Sum(5, 3)":   func() { tree.Sum(5, 3) },
		"Sum(3, n+1)": func() { tree.Sum(3, 11) },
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
