// Package mincostflow solves minimum cost flow problems with the successive
// shortest path method and potentials.
//
// Port of AtCoder Library's mincostflow.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/mincostflow.hpp
package mincostflow

import "math"

// Edge is the state of an edge added by AddEdge.
type Edge struct {
	From, To, Cap, Flow, Cost int
}

// Point is the minimum total cost of one amount of flow.
type Point struct {
	Flow, Cost int
}

// arc is one direction of an edge in the residual graph.
type arc struct {
	to, rev int // rev is the index of the opposite arc
	cap     int // residual capacity
	cost    int
}

// item is an entry of the priority queue.
type item struct {
	dist, to int
}

// Graph is a directed graph with capacities and costs.
type Graph struct {
	n     int
	edges []Edge
}

// New returns a graph of n vertices and no edges.
func New(n int) *Graph {
	return &Graph{n: n}
}

// AddEdge adds an edge and returns its number, counted from 0.
// The capacity and the cost must not be negative.
func (g *Graph) AddEdge(from, to, capacity, cost int) int {
	if from < 0 || from >= g.n || to < 0 || to >= g.n || capacity < 0 || cost < 0 {
		panic("mincostflow: invalid edge")
	}
	g.edges = append(g.edges, Edge{From: from, To: to, Cap: capacity, Cost: cost})
	return len(g.edges) - 1
}

// Edge returns the current state of the i-th edge.
func (g *Graph) Edge(i int) Edge {
	return g.edges[i]
}

// Edges returns all edges in the order they were added.
func (g *Graph) Edges() []Edge {
	return append([]Edge(nil), g.edges...)
}

// Flow sends as much as possible from s to t at the minimum cost.
func (g *Graph) Flow(s, t int) (flow, cost int) {
	return g.FlowLimit(s, t, math.MaxInt)
}

// FlowLimit sends at most limit from s to t at the minimum cost.
func (g *Graph) FlowLimit(s, t, limit int) (flow, cost int) {
	points := g.SlopeLimit(s, t, limit)
	last := points[len(points)-1]
	return last.Flow, last.Cost
}

// Slope returns the corner points of the piecewise linear function from the
// amount of flow to its minimum cost, starting at (0, 0).
func (g *Graph) Slope(s, t int) []Point {
	return g.SlopeLimit(s, t, math.MaxInt)
}

// SlopeLimit is Slope for flows of at most limit.
func (g *Graph) SlopeLimit(s, t, limit int) []Point {
	if s == t {
		panic("mincostflow: s and t must differ")
	}
	n, m := g.n, len(g.edges)

	// Build the residual graph in compressed sparse row form: the arcs of v
	// are arcs[start[v]:start[v+1]].
	start := make([]int, n+1)
	for _, e := range g.edges {
		start[e.From+1]++
		start[e.To+1]++
	}
	for v := range n {
		start[v+1] += start[v]
	}
	arcs := make([]arc, 2*m)
	next := append([]int(nil), start[:n]...)
	forward := make([]int, m)
	for i, e := range g.edges {
		a := next[e.From]
		next[e.From]++
		b := next[e.To]
		next[e.To]++
		forward[i] = a
		arcs[a] = arc{e.To, b, e.Cap - e.Flow, e.Cost}
		arcs[b] = arc{e.From, a, e.Flow, -e.Cost}
	}

	// cost + dual[from] - dual[to] >= 0 holds for every residual arc.
	dual, dist := make([]int, n), make([]int, n)
	prev := make([]int, n) // arc from a vertex back towards s
	visited := make([]bool, n)
	var zero []int // vertices at the current distance, which skip the heap
	var heap []item

	push := func(x item) {
		heap = append(heap, x)
		i := len(heap) - 1
		for i > 0 && heap[(i-1)/2].dist > x.dist {
			heap[i] = heap[(i-1)/2]
			i = (i - 1) / 2
		}
		heap[i] = x
	}
	pop := func() int {
		top, x := heap[0].to, heap[len(heap)-1]
		heap = heap[:len(heap)-1]
		i := 0
		for c := 1; c < len(heap); c = 2*i + 1 {
			if c+1 < len(heap) && heap[c+1].dist < heap[c].dist {
				c++
			}
			if heap[c].dist >= x.dist {
				break
			}
			heap[i] = heap[c]
			i = c
		}
		if i < len(heap) {
			heap[i] = x
		}
		return top
	}

	// shortest runs Dijkstra's algorithm and updates the potentials.
	shortest := func() bool {
		for i := range dist {
			dist[i] = math.MaxInt
		}
		clear(visited)
		zero, heap = append(zero[:0], s), heap[:0]
		dist[s] = 0
		for len(zero) > 0 || len(heap) > 0 {
			var v int
			if len(zero) > 0 {
				v, zero = zero[len(zero)-1], zero[:len(zero)-1]
			} else {
				v = pop()
			}
			if visited[v] {
				continue
			}
			visited[v] = true
			if v == t {
				break
			}
			for i := start[v]; i < start[v+1]; i++ {
				a := arcs[i]
				if a.cap == 0 {
					continue
				}
				reduced := a.cost - dual[a.to] + dual[v]
				if dist[a.to]-dist[v] > reduced {
					d := dist[v] + reduced
					dist[a.to] = d
					prev[a.to] = a.rev
					if d == dist[v] {
						zero = append(zero, a.to)
					} else {
						push(item{d, a.to})
					}
				}
			}
		}
		if !visited[t] {
			return false
		}
		for v := range n {
			if visited[v] {
				dual[v] -= dist[t] - dist[v]
			}
		}
		return true
	}

	flow, cost, prevPerFlow := 0, 0, -1
	points := []Point{{0, 0}}
	for flow < limit && shortest() {
		c := limit - flow
		for v := t; v != s; v = arcs[prev[v]].to {
			c = min(c, arcs[arcs[prev[v]].rev].cap)
		}
		for v := t; v != s; v = arcs[prev[v]].to {
			a := &arcs[prev[v]]
			a.cap += c
			arcs[a.rev].cap -= c
		}
		perFlow := -dual[s]
		flow += c
		cost += c * perFlow
		// Merge segments of the same slope.
		if prevPerFlow == perFlow {
			points = points[:len(points)-1]
		}
		points = append(points, Point{flow, cost})
		prevPerFlow = perFlow
	}

	for i := range g.edges {
		g.edges[i].Flow = g.edges[i].Cap - arcs[forward[i]].cap
	}
	return points
}
