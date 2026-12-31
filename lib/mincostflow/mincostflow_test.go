package mincostflow

import (
	"math/rand/v2"
	"testing"
)

// brute tries every assignment of edge flows and returns the minimum cost of
// each amount of flow from vertex 0 to vertex n-1.
func brute(n int, edges []Edge) map[int]int {
	best := map[int]int{}
	net := make([]int, n)
	var rec func(i, cost int)
	rec = func(i, cost int) {
		if i == len(edges) {
			for _, x := range net[1 : n-1] {
				if x != 0 {
					return
				}
			}
			if c, ok := best[net[0]]; net[0] >= 0 && (!ok || cost < c) {
				best[net[0]] = cost
			}
			return
		}
		e := edges[i]
		for f := range e.Cap + 1 {
			net[e.From] += f
			net[e.To] -= f
			rec(i+1, cost+f*e.Cost)
			net[e.From] -= f
			net[e.To] += f
		}
	}
	rec(0, 0)
	return best
}

func TestAgainstBruteForce(t *testing.T) {
	for range 3000 {
		n := 2 + rand.IntN(4)
		g := New(n)
		for range rand.IntN(8) {
			g.AddEdge(rand.IntN(n), rand.IntN(n), rand.IntN(3), rand.IntN(5))
		}
		best := brute(n, g.Edges())
		maxFlow := 0
		for f := range best {
			maxFlow = max(maxFlow, f)
		}

		points := g.Slope(0, n-1)
		if points[0] != (Point{}) || points[len(points)-1].Flow != maxFlow {
			t.Fatalf("points %v, max flow %d", points, maxFlow)
		}
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			per := (b.Cost - a.Cost) / (b.Flow - a.Flow)
			for f := a.Flow; f <= b.Flow; f++ {
				if got := a.Cost + (f-a.Flow)*per; got != best[f] {
					t.Fatalf("cost of %d is %d, want %d (%v)", f, got, best[f], g.Edges())
				}
			}
		}
		cost := 0
		for _, e := range g.Edges() {
			cost += e.Flow * e.Cost
		}
		if cost != best[maxFlow] {
			t.Fatalf("edge flows cost %d, want %d", cost, best[maxFlow])
		}
	}
}

func TestFlowLimit(t *testing.T) {
	g := New(2)
	g.AddEdge(0, 1, 3, 2)
	g.AddEdge(0, 1, 3, 5)
	if f, c := g.FlowLimit(0, 1, 4); f != 4 || c != 11 {
		t.Fatal(f, c)
	}
	// A second call continues from the current flow.
	if f, c := g.Flow(0, 1); f != 2 || c != 10 {
		t.Fatal(f, c)
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	g := New(2)
	for name, f := range map[string]func(){
		"Slope(-1, 1)":      func() { g.Slope(-1, 1) },
		"Slope(1, 1)":       func() { g.Slope(1, 1) },
		"negative capacity": func() { g.AddEdge(0, 0, -1, 0) },
		"negative cost":     func() { g.AddEdge(0, 0, 0, -1) },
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
