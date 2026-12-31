package mathx

import (
	"math/big"
	"testing"
)

// brute adds the terms one by one. big.Int.Div rounds down for positive m.
func brute(n, m, a, b int) int {
	sum := new(big.Int)
	for i := range n {
		y := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(int64(i)))
		y.Add(y, big.NewInt(int64(b)))
		sum.Add(sum, y.Div(y, big.NewInt(int64(m))))
	}
	return int(sum.Int64())
}

func check(t *testing.T, n, m, a, b int) {
	t.Helper()
	if got, want := FloorSum(n, m, a, b), brute(n, m, a, b); got != want {
		t.Fatalf("FloorSum(%d, %d, %d, %d) = %d, want %d", n, m, a, b, got, want)
	}
}

func TestSmall(t *testing.T) {
	for n := range 12 {
		for m := 1; m < 12; m++ {
			for a := -15; a <= 15; a++ {
				for b := -15; b <= 15; b++ {
					check(t, n, m, a, b)
				}
			}
		}
	}
}

func TestLarge(t *testing.T) {
	const big = 1_000_000_000
	check(t, 1000, big, big-1, big-1)
	check(t, 1000, 1<<32-1, 1<<32-2, 1<<32-2)
	check(t, 1000, 7, -big, big)
}
