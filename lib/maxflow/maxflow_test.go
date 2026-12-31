package maxflow

import (
	"math"
	"math/rand/v2"
	"testing"
)

// check verifies that the edge flows form a flow of the given value from s to t.
func check(t *testing.T, g *Graph, n, s, sink, value int) {
	t.Helper()
	net := make([]int, n)
	for _, e := range g.Edges() {
		if e.Flow < 0 || e.Flow > e.Cap {
			t.Fatalf("bad edge %+v", e)
		}
		net[e.From] += e.Flow
		net[e.To] -= e.Flow
	}
	for v, x := range net {
		want := 0
		if v == s {
			want = value
		} else if v == sink {
			want = -value
		}
		if x != want {
			t.Fatalf("net flow of %d is %d, want %d", v, x, want)
		}
	}
}

// The maximum flow equals the minimum over all cuts.
func TestAgainstCuts(t *testing.T) {
	for range 3000 {
		n := 2 + rand.IntN(6)
		s, sink := 0, n-1
		g := New(n)
		for range rand.IntN(15) {
			g.AddEdge(rand.IntN(n), rand.IntN(n), rand.IntN(10))
		}
		best := math.MaxInt
		for set := range 1 << n {
			if set>>s&1 == 0 || set>>sink&1 == 1 {
				continue
			}
			cut := 0
			for _, e := range g.Edges() {
				if set>>e.From&1 == 1 && set>>e.To&1 == 0 {
					cut += e.Cap
				}
			}
			best = min(best, cut)
		}

		limit := rand.IntN(20)
		first := g.FlowLimit(s, sink, limit)
		if first != min(limit, best) {
			t.Fatalf("FlowLimit(%d) = %d, max flow %d", limit, first, best)
		}
		check(t, g, n, s, sink, first)
		if total := first + g.Flow(s, sink); total != best {
			t.Fatalf("Flow = %d, want %d", total, best)
		}
		check(t, g, n, s, sink, best)

		side := g.MinCut(s)
		cut := 0
		for _, e := range g.Edges() {
			if side[e.From] && !side[e.To] {
				cut += e.Cap
			}
		}
		if side[sink] || cut != best {
			t.Fatalf("MinCut has capacity %d, want %d", cut, best)
		}
	}
}

func TestChangeEdge(t *testing.T) {
	g := New(2)
	e := g.AddEdge(0, 1, 5)
	g.Flow(0, 1)
	g.ChangeEdge(e, 10, 3)
	if got := g.Edge(e); got != (Edge{0, 1, 10, 3}) {
		t.Fatalf("%+v", got)
	}
	if f := g.Flow(0, 1); f != 7 {
		t.Fatal(f)
	}
}

func TestSelfLoop(t *testing.T) {
	g := New(3)
	e := g.AddEdge(0, 0, 100)
	if got := g.Edge(e); got != (Edge{0, 0, 100, 0}) {
		t.Fatalf("%+v", got)
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	g := New(2)
	g.AddEdge(0, 1, 1)
	for name, f := range map[string]func(){
		"Flow(0, 0)":          func() { g.Flow(0, 0) },
		"negative capacity":   func() { g.AddEdge(0, 1, -1) },
		"vertex out of range": func() { g.AddEdge(0, 2, 1) },
		"flow over capacity":  func() { g.ChangeEdge(0, 1, 2) },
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
