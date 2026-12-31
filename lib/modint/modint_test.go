package modint

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// check compares every operation with math/big.
func check[M Modulus](t *testing.T) {
	t.Helper()
	m := big.NewInt(int64(mod[M]()))
	reduce := func(x *big.Int) int { return int(new(big.Int).Mod(x, m).Int64()) }
	for range 3000 {
		x, y := rand.IntN(2001)-1000, rand.Int()-rand.Int()
		a, b := New[M](x), New[M](y)
		bx, by := big.NewInt(int64(x)), big.NewInt(int64(y))
		for name, c := range map[string][2]int{
			"New": {b.Val(), reduce(by)},
			"Add": {a.Add(b).Val(), reduce(new(big.Int).Add(bx, by))},
			"Sub": {a.Sub(b).Val(), reduce(new(big.Int).Sub(bx, by))},
			"Neg": {b.Neg().Val(), reduce(new(big.Int).Neg(by))},
			"Mul": {a.Mul(b).Val(), reduce(new(big.Int).Mul(bx, by))},
		} {
			if c[0] != c[1] {
				t.Fatalf("mod %v: %s(%d, %d) = %d, want %d", m, name, x, y, c[0], c[1])
			}
		}

		e := rand.IntN(100)
		if got, want := b.Pow(e).Val(), int(new(big.Int).Exp(big.NewInt(int64(b.Val())), big.NewInt(int64(e)), m).Int64()); got != want {
			t.Fatalf("mod %v: Pow(%d, %d) = %d, want %d", m, y, e, got, want)
		}
		if new(big.Int).GCD(nil, nil, big.NewInt(int64(b.Val())), m).Int64() == 1 {
			if b.Mul(b.Inv()) != New[M](1) || a.Div(b).Mul(b) != a {
				t.Fatalf("mod %v: Inv(%d) is wrong", m, y)
			}
		}
	}
}

func TestStatic(t *testing.T) {
	check[M998244353](t)
	check[M1000000007](t)
}

func TestDynamic(t *testing.T) {
	defer SetMod(998244353)
	for _, m := range []int{1, 2, 12, 1000, math.MaxInt32} {
		SetMod(m)
		check[Dynamic](t)
	}
}

func TestString(t *testing.T) {
	if s := fmt.Sprint(New[M998244353](-1)); s != "998244352" {
		t.Fatal(s)
	}
}

func TestNoInverse(t *testing.T) {
	defer func() {
		SetMod(998244353)
		if recover() == nil {
			t.Fatal("Inv of a value sharing a factor must panic")
		}
	}()
	SetMod(12)
	New[Dynamic](4).Inv()
}
