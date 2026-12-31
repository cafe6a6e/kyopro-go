// Package scc decomposes a directed graph into strongly connected components
// with Tarjan's algorithm.
//
// Port of AtCoder Library's scc.hpp and internal_scc.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/scc.hpp
// https://github.com/atcoder/ac-library/blob/master/atcoder/internal_scc.hpp
package scc

// Graph is a directed graph.
type Graph struct {
	n     int
	edges [][2]int
}

// New returns a graph of n vertices and no edges.
func New(n int) *Graph {
	return &Graph{n: n}
}

// AddEdge adds an edge.
func (g *Graph) AddEdge(from, to int) {
	if from < 0 || from >= g.n || to < 0 || to >= g.n {
		panic("scc: vertex is out of range")
	}
	g.edges = append(g.edges, [2]int{from, to})
}

// SCC returns the strongly connected components in topological order: no edge
// goes from a component to an earlier one. Vertices are ascending within a
// component. It takes O(n+m) time.
func (g *Graph) SCC() [][]int {
	count, ids := g.IDs()
	sizes := make([]int, count)
	for _, id := range ids {
		sizes[id]++
	}
	groups := make([][]int, count)
	for i, size := range sizes {
		groups[i] = make([]int, 0, size)
	}
	for v, id := range ids {
		groups[id] = append(groups[id], v)
	}
	return groups
}

// IDs returns the number of components and the component of each vertex,
// numbered in topological order.
func (g *Graph) IDs() (int, []int) {
	n := g.n
	// Neighbours of v are to[start[v]:start[v+1]].
	start, to := make([]int, n+1), make([]int, len(g.edges))
	for _, e := range g.edges {
		start[e[0]+1]++
	}
	for v := range n {
		start[v+1] += start[v]
	}
	next := append([]int(nil), start[:n]...)
	for _, e := range g.edges {
		to[next[e[0]]] = e[1]
		next[e[0]]++
	}

	// ord is the visiting order, -1 before the visit, and n once the vertex
	// belongs to a component.
	low, ord, ids := make([]int, n), make([]int, n), make([]int, n)
	for v := range ord {
		ord[v] = -1
	}
	visited := make([]int, 0, n)
	now, count := 0, 0
	// Goroutine stacks grow as needed, so deep recursion is safe.
	var dfs func(v int)
	dfs = func(v int) {
		low[v], ord[v] = now, now
		now++
		visited = append(visited, v)
		for _, w := range to[start[v]:start[v+1]] {
			if ord[w] == -1 {
				dfs(w)
				low[v] = min(low[v], low[w])
			} else {
				low[v] = min(low[v], ord[w])
			}
		}
		if low[v] != ord[v] {
			return
		}
		for {
			u := visited[len(visited)-1]
			visited = visited[:len(visited)-1]
			ord[u], ids[u] = n, count
			if u == v {
				break
			}
		}
		count++
	}
	for v := range n {
		if ord[v] == -1 {
			dfs(v)
		}
	}
	// Tarjan finds the components in reverse topological order.
	for v := range ids {
		ids[v] = count - 1 - ids[v]
	}
	return count, ids
}
