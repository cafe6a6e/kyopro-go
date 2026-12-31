package fenwick

import (
	"math/rand/v2"
	"testing"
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
