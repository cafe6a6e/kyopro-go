package input

import (
	"reflect"
	"strings"
	"testing"
)

func TestMatrix(t *testing.T) {
	in := New(strings.NewReader("1 2 3\n4 5 6\n1 2\n3 4"))
	var (
		m     = in.Matrix(2, 3)
		edges = in.IndexMatrix(2, 2)
	)
	if !reflect.DeepEqual(m, [][]int{{1, 2, 3}, {4, 5, 6}}) || !reflect.DeepEqual(edges, [][]int{{0, 1}, {2, 3}}) {
		t.Fatal(m, edges)
	}
}

func TestReader(t *testing.T) {
	in := New(strings.NewReader("3\n1 2 3\r\n-4 2.5  abc\n#.\n.#\n1 2\n" + strings.Repeat("x", 100000)))
	var (
		n     = in.Int()
		a     = in.Indexes(n)
		x     = in.Int()
		f     = in.Float()
		s     = in.String()
		grid  = in.Strings(2)
		pairs = Slice(1, func() [2]int { return [2]int{in.Int(), in.Index()} })
		long  = in.String()
	)
	got := []any{n, a, x, f, s, grid, pairs, len(long)}
	want := []any{3, []int{0, 1, 2}, -4, 2.5, "abc", []string{"#.", ".#"}, [][2]int{{1, 1}}, 100000}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("reading past the end did not panic")
		}
	}()
	in.Int()
}
