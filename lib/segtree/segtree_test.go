package segtree

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// String concatenation is not commutative, so it detects a wrong order.
func TestAgainstArray(t *testing.T) {
	concat := func(a, b string) string { return a + b }
	for n := range 35 {
		array := make([]string, n)
		for i := range array {
			array[i] = string(rune('a' + rand.IntN(26)))
		}
		tree := From(array, concat, "")
		if New(n, concat, "").AllProd() != "" {
			t.Fatal("New must start with identities")
		}
		for range 200 {
			if n > 0 {
				p := rand.IntN(n)
				array[p] = strings.Repeat(string(rune('a'+rand.IntN(26))), rand.IntN(3))
				tree.Set(p, array[p])
				if tree.Get(p) != array[p] {
					t.Fatal("Get")
				}
			}
			l := rand.IntN(n + 1)
			r := l + rand.IntN(n-l+1)
			if got, want := tree.Prod(l, r), strings.Join(array[l:r], ""); got != want {
				t.Fatalf("n=%d: Prod(%d, %d) = %q, want %q", n, l, r, got, want)
			}
			if tree.AllProd() != strings.Join(array, "") {
				t.Fatal("AllProd")
			}

			limit := rand.IntN(2*n + 1)
			short := func(s string) bool { return len(s) <= limit }
			right := l
			for right < n && short(strings.Join(array[l:right+1], "")) {
				right++
			}
			if got := tree.MaxRight(l, short); got != right {
				t.Fatalf("n=%d: MaxRight(%d) = %d, want %d", n, l, got, right)
			}
			left := r
			for left > 0 && short(strings.Join(array[left-1:r], "")) {
				left--
			}
			if got := tree.MinLeft(r, short); got != left {
				t.Fatalf("n=%d: MinLeft(%d) = %d, want %d", n, r, got, left)
			}
		}
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	tree := New(10, func(a, b int) int { return a + b }, 0)
	all := func(int) bool { return true }
	for name, f := range map[string]func(){
		"Get(-1)":       func() { tree.Get(-1) },
		"Set(n, ...)":   func() { tree.Set(10, 0) },
		"Prod(3, 2)":    func() { tree.Prod(3, 2) },
		"Prod(0, n+1)":  func() { tree.Prod(0, 11) },
		"MaxRight(n+1)": func() { tree.MaxRight(11, all) },
		"MinLeft(-1)":   func() { tree.MinLeft(-1, all) },
		"f(e) is false": func() { tree.MaxRight(0, func(int) bool { return false }) },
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
