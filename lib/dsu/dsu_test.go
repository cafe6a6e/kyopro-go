package dsu

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestDSU(t *testing.T) {
	d := New(5)
	d.Merge(0, 1)
	d.Merge(3, 4)
	leader := d.Merge(1, 4)

	if !d.Same(0, 3) || d.Same(0, 2) {
		t.Fatal("unexpected connectivity")
	}
	if d.Leader(3) != leader || d.Merge(0, 3) != leader {
		t.Fatal("unexpected leader")
	}
	if d.Size(4) != 4 || d.Size(2) != 1 {
		t.Fatal("unexpected size")
	}
	got := d.Groups()
	want := [][]int{{0, 1, 3, 4}, {2}}
	if leader == 3 {
		want = [][]int{{2}, {0, 1, 3, 4}}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Groups() = %v, want %v", got, want)
	}
}

func TestEmpty(t *testing.T) {
	if g := New(0).Groups(); len(g) != 0 {
		t.Fatalf("Groups() = %v", g)
	}
}

// Compare with relabelling every member of a group on each merge.
func TestAgainstLabels(t *testing.T) {
	for range 2000 {
		n := 1 + rand.IntN(12)
		d, label := New(n), make([]int, n)
		for i := range label {
			label[i] = i
		}
		for range rand.IntN(20) {
			a, b := rand.IntN(n), rand.IntN(n)
			leader := d.Merge(a, b)
			for i, old := 0, label[b]; i < n; i++ {
				if label[i] == old {
					label[i] = label[a]
				}
			}
			if d.Leader(a) != leader || d.Leader(b) != leader {
				t.Fatal("Merge must return the leader")
			}
			x, y := rand.IntN(n), rand.IntN(n)
			size := 0
			for _, l := range label {
				if l == label[x] {
					size++
				}
			}
			if d.Same(x, y) != (label[x] == label[y]) || d.Size(x) != size {
				t.Fatalf("Same(%d, %d) or Size(%d) is wrong for %v", x, y, x, label)
			}
		}
		total := 0
		for _, g := range d.Groups() {
			total += len(g)
			for _, v := range g {
				if label[v] != label[g[0]] || len(g) != d.Size(v) {
					t.Fatal(d.Groups(), label)
				}
			}
		}
		if total != n {
			t.Fatal(d.Groups())
		}
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	d := New(3)
	for name, f := range map[string]func(){
		"Leader(-1)":  func() { d.Leader(-1) },
		"Leader(n)":   func() { d.Leader(3) },
		"Merge(0, n)": func() { d.Merge(0, 3) },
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
