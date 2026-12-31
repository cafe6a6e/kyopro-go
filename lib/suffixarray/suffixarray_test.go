package suffixarray

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func check(t *testing.T, s string) {
	t.Helper()
	want := make([]int, len(s))
	for i := range want {
		want[i] = i
	}
	slices.SortFunc(want, func(l, r int) int { return strings.Compare(s[l:], s[r:]) })
	sa := New(s)
	if !slices.Equal(sa, want) {
		t.Fatalf("New(%q) = %v, want %v", s, sa, want)
	}

	lcp := LCP(s, sa)
	if len(lcp) != max(len(s)-1, 0) {
		t.Fatalf("LCP(%q) has length %d", s, len(lcp))
	}
	for i, got := range lcp {
		a, b := s[sa[i]:], s[sa[i+1]:]
		h := 0
		for h < len(a) && h < len(b) && a[h] == b[h] {
			h++
		}
		if got != h {
			t.Fatalf("LCP(%q)[%d] = %d, want %d", s, i, got, h)
		}
	}
}

// Small alphabets give many repeats, which exercise the recursion.
func TestAgainstSort(t *testing.T) {
	for range 20000 {
		b := make([]byte, rand.IntN(120))
		letters := 1 + rand.IntN(4)
		for i := range b {
			b[i] = byte('a' + rand.IntN(letters))
		}
		check(t, string(b))
	}
}

func TestPatterns(t *testing.T) {
	for _, s := range []string{
		strings.Repeat("a", 1000), strings.Repeat("ab", 500), strings.Repeat("abaab", 200),
		"\x00\xff\x00\xff\x00\x00\xff\xff\x00\xff\x00",
	} {
		check(t, s)
	}
}

func TestFromInts(t *testing.T) {
	got := FromInts([]int{1000, 0, 1000, 0, 5}, 1000)
	if want := []int{3, 1, 4, 2, 0}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
