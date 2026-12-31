package dsu

import (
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
