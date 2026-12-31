package orderedset

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

// verify checks the invariants of the treap.
func verify[T any](t *testing.T, n *node[T]) {
	t.Helper()
	if n == nil {
		return
	}
	for _, c := range []*node[T]{n.left, n.right} {
		if c != nil && c.priority > n.priority {
			t.Fatal("heap order is broken")
		}
		verify(t, c)
	}
	if n.count < 1 || n.size != n.left.total()+n.count+n.right.total() {
		t.Fatal("wrong size")
	}
}

// Compare every operation with a sorted slice.
func TestAgainstSlice(t *testing.T) {
	for trial := range 600 {
		multi := trial%2 == 0
		s := New[int]()
		if multi {
			s = NewMulti[int]()
		}
		var a []int
		for range 300 {
			x := rand.IntN(30) - 5
			i, found := slices.BinarySearch(a, x)
			if rand.IntN(3) > 0 {
				want := multi || !found
				if want {
					a = slices.Insert(a, i, x)
				}
				if s.Add(x) != want {
					t.Fatal("Add")
				}
			} else {
				if found {
					a = slices.Delete(a, i, i+1)
				}
				if s.Remove(x) != found {
					t.Fatal("Remove")
				}
			}
			verify(t, s.root)
			if s.Len() != len(a) || !slices.Equal(slices.Collect(s.All()), a) {
				t.Fatalf("got %v, want %v", slices.Collect(s.All()), a)
			}

			y := rand.IntN(34) - 7
			lo, _ := slices.BinarySearch(a, y)   // first >= y
			hi, _ := slices.BinarySearch(a, y+1) // first > y
			check := func(name string, got int, ok bool, i int) {
				t.Helper()
				want, wantOK := 0, 0 <= i && i < len(a)
				if wantOK {
					want = a[i]
				}
				if got != want || ok != wantOK {
					t.Fatalf("%s(%d) = %d, %v in %v", name, y, got, ok, a)
				}
			}
			v, ok := s.Ceil(y)
			check("Ceil", v, ok, lo)
			v, ok = s.Higher(y)
			check("Higher", v, ok, hi)
			v, ok = s.Floor(y)
			check("Floor", v, ok, hi-1)
			v, ok = s.Lower(y)
			check("Lower", v, ok, lo-1)
			v, ok = s.Min()
			check("Min", v, ok, 0)
			v, ok = s.Max()
			check("Max", v, ok, len(a)-1)
			k := rand.IntN(len(a)+3) - 1
			v, ok = s.At(k)
			check("At", v, ok, k)
			if s.Rank(y) != lo || s.Count(y) != hi-lo || s.Contains(y) != (hi > lo) {
				t.Fatalf("Rank or Count of %d in %v", y, a)
			}
		}
	}
}

func TestFunc(t *testing.T) {
	type pair struct{ x, y int }
	// Descending by x, then ascending by y.
	s := NewFunc(func(a, b pair) int { return cmp.Or(cmp.Compare(b.x, a.x), cmp.Compare(a.y, b.y)) }, false)
	for _, p := range []pair{{1, 2}, {3, 1}, {1, 1}, {3, 1}} {
		s.Add(p)
	}
	if got, want := slices.Collect(s.All()), []pair{{3, 1}, {1, 1}, {1, 2}}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

// Sorted insertion would degenerate an unbalanced tree.
func TestSortedInsertion(t *testing.T) {
	s := New[int]()
	for i := range 200000 {
		s.Add(i)
	}
	var height func(*node[int]) int
	height = func(n *node[int]) int {
		if n == nil {
			return 0
		}
		return 1 + max(height(n.left), height(n.right))
	}
	if h := height(s.root); h > 80 {
		t.Fatalf("height %d", h)
	}
}
