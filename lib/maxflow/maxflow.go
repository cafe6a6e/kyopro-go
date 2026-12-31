// Package maxflow solves maximum flow problems with Dinic's algorithm.
//
// Port of AtCoder Library's maxflow.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/maxflow.hpp
package maxflow

import "math"

// Edge is the state of an edge added by AddEdge.
type Edge struct {
	From, To, Cap, Flow int
}

// arc is one direction of an edge in the residual graph.
type arc struct {
	to, rev int // rev is the index of the opposite arc in g[to]
	cap     int // residual capacity
}

// Graph is a directed graph with capacities.
type Graph struct {
	g   [][]arc
	pos [][2]int // vertex and index of the forward arc of each edge
}

// New returns a graph of n vertices and no edges.
func New(n int) *Graph {
	return &Graph{g: make([][]arc, n)}
}

// AddEdge adds an edge and returns its number, counted from 0.
func (gr *Graph) AddEdge(from, to, capacity int) int {
	if capacity < 0 {
		panic("maxflow: negative capacity")
	}
	m := len(gr.pos)
	fromID, toID := len(gr.g[from]), len(gr.g[to])
	if from == to {
		toID++
	}
	gr.pos = append(gr.pos, [2]int{from, fromID})
	gr.g[from] = append(gr.g[from], arc{to, toID, capacity})
	gr.g[to] = append(gr.g[to], arc{from, fromID, 0})
	return m
}

// Edge returns the current state of the i-th edge.
func (gr *Graph) Edge(i int) Edge {
	from := gr.pos[i][0]
	a := gr.g[from][gr.pos[i][1]]
	r := gr.g[a.to][a.rev]
	return Edge{From: from, To: a.to, Cap: a.cap + r.cap, Flow: r.cap}
}

// Edges returns all edges in the order they were added.
func (gr *Graph) Edges() []Edge {
	edges := make([]Edge, len(gr.pos))
	for i := range edges {
		edges[i] = gr.Edge(i)
	}
	return edges
}

// ChangeEdge sets the capacity and flow of the i-th edge only.
func (gr *Graph) ChangeEdge(i, capacity, flow int) {
	if flow < 0 || capacity < flow {
		panic("maxflow: flow is out of range")
	}
	a := &gr.g[gr.pos[i][0]][gr.pos[i][1]]
	a.cap = capacity - flow
	gr.g[a.to][a.rev].cap = flow
}

// Flow augments as much as possible from s to t and returns the amount.
func (gr *Graph) Flow(s, t int) int {
	return gr.FlowLimit(s, t, math.MaxInt)
}

// FlowLimit augments at most limit from s to t and returns the amount.
func (gr *Graph) FlowLimit(s, t, limit int) int {
	if s == t {
		panic("maxflow: s and t must differ")
	}
	n := len(gr.g)
	level, iter, queue := make([]int, n), make([]int, n), make([]int, 0, n)

	bfs := func() {
		for i := range level {
			level[i] = -1
		}
		level[s] = 0
		queue = append(queue[:0], s)
		for head := 0; head < len(queue); head++ {
			v := queue[head]
			for _, a := range gr.g[v] {
				if a.cap == 0 || level[a.to] >= 0 {
					continue
				}
				level[a.to] = level[v] + 1
				if a.to == t {
					return
				}
				queue = append(queue, a.to)
			}
		}
	}
	// dfs walks from t back to s along the level graph.
	var dfs func(v, up int) int
	dfs = func(v, up int) int {
		if v == s {
			return up
		}
		res, levelV := 0, level[v]
		for ; iter[v] < len(gr.g[v]); iter[v]++ {
			a := &gr.g[v][iter[v]]
			back := &gr.g[a.to][a.rev]
			if levelV <= level[a.to] || back.cap == 0 {
				continue
			}
			d := dfs(a.to, min(up-res, back.cap))
			if d <= 0 {
				continue
			}
			a.cap += d
			back.cap -= d
			res += d
			if res == up {
				return res
			}
		}
		level[v] = n
		return res
	}

	flow := 0
	for flow < limit {
		bfs()
		if level[t] == -1 {
			break
		}
		clear(iter)
		f := dfs(t, limit-flow)
		if f == 0 {
			break
		}
		flow += f
	}
	return flow
}

// MinCut reports which vertices are reachable from s in the residual graph.
// After Flow(s, t) these form the s side of a minimum cut.
func (gr *Graph) MinCut(s int) []bool {
	visited := make([]bool, len(gr.g))
	visited[s] = true
	queue := []int{s}
	for head := 0; head < len(queue); head++ {
		for _, a := range gr.g[queue[head]] {
			if a.cap > 0 && !visited[a.to] {
				visited[a.to] = true
				queue = append(queue, a.to)
			}
		}
	}
	return visited
}
