package mathx

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// values includes the extremes, where naive products and negations overflow.
func value() int {
	switch rand.IntN(4) {
	case 0:
		return rand.IntN(41) - 20
	case 1:
		return math.MaxInt - rand.IntN(3)
	case 2:
		return math.MinInt + rand.IntN(3)
	}
	return int(rand.Uint64())
}

func modulus() int {
	switch rand.IntN(3) {
	case 0:
		return 1 + rand.IntN(30)
	case 1:
		return math.MaxInt - rand.IntN(3)
	}
	return 1 + rand.IntN(math.MaxInt-1)
}

func TestPowMod(t *testing.T) {
	for range 20000 {
		x, n, m := value(), rand.IntN(1000), modulus()
		if rand.IntN(4) == 0 {
			n = math.MaxInt - rand.IntN(3)
		}
		bm := big.NewInt(int64(m))
		base := new(big.Int).Mod(big.NewInt(int64(x)), bm)
		want := new(big.Int).Exp(base, big.NewInt(int64(n)), bm)
		if got := PowMod(x, n, m); int64(got) != want.Int64() {
			t.Fatalf("PowMod(%d, %d, %d) = %d, want %v", x, n, m, got, want)
		}
	}
}

func TestInvMod(t *testing.T) {
	coprime := 0
	for range 40000 {
		x, m := value(), modulus()
		bm := big.NewInt(int64(m))
		r := new(big.Int).Mod(big.NewInt(int64(x)), bm)
		if new(big.Int).GCD(nil, nil, r, bm).Int64() != 1 {
			continue
		}
		coprime++
		y := InvMod(x, m)
		product := new(big.Int).Mul(r, big.NewInt(int64(y)))
		if y < 0 || y >= m || product.Mod(product, bm).Int64() != int64(1%m) {
			t.Fatalf("InvMod(%d, %d) = %d", x, m, y)
		}
	}
	if coprime < 1000 {
		t.Fatal("too few cases", coprime)
	}
}

func TestModInvalid(t *testing.T) {
	for name, f := range map[string]func(){
		"PowMod(n < 0)": func() { PowMod(2, -1, 5) },
		"PowMod(m = 0)": func() { PowMod(2, 1, 0) },
		"InvMod(m = 0)": func() { InvMod(1, 0) },
		"InvMod(0, 5)":  func() { InvMod(0, 5) },
		"InvMod(4, 12)": func() { InvMod(4, 12) },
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
