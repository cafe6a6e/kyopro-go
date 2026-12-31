package convolution

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func naive(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return []int{}
	}
	c := make([]int, len(a)+len(b)-1)
	for i, x := range a {
		for j, y := range b {
			c[i+j] = (c[i+j] + (x%Mod+Mod)%Mod*((y%Mod+Mod)%Mod)) % Mod
		}
	}
	return c
}

// Lengths on both sides of the switch to the transform, and powers of two.
func TestAgainstNaive(t *testing.T) {
	lengths := []int{0, 1, 2, 59, 60, 61, 64, 65, 100, 128, 129, 500}
	random := func(n int) []int {
		a := make([]int, n)
		for i := range a {
			a[i] = rand.IntN(4*Mod) - 2*Mod
			if rand.IntN(4) == 0 {
				a[i] = Mod - 1
			}
		}
		return a
	}
	for _, n := range lengths {
		for _, m := range lengths {
			a, b := random(n), random(m)
			keepA, keepB := slices.Clone(a), slices.Clone(b)
			if got, want := Convolve(a, b), naive(a, b); !slices.Equal(got, want) {
				t.Fatalf("lengths %d and %d differ", n, m)
			}
			if !slices.Equal(a, keepA) || !slices.Equal(b, keepB) {
				t.Fatal("input was modified")
			}
		}
	}
}
