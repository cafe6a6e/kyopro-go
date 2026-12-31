package scc

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Compare with the transitive closure.
func TestAgainstReachability(t *testing.T) {
	for range 5000 {
		n := rand.IntN(9)
		g := New(n)
		reach := make([][]bool, n)
		for i := range reach {
			reach[i] = make([]bool, n)
			reach[i][i] = true
		}
		var edges [][2]int
		if n > 0 {
			for range rand.IntN(20) {
				a, b := rand.IntN(n), rand.IntN(n)
				g.AddEdge(a, b)
				edges = append(edges, [2]int{a, b})
				reach[a][b] = true
			}
		}
		for k := range n {
			for i := range n {
				for j := range n {
					reach[i][j] = reach[i][j] || reach[i][k] && reach[k][j]
				}
			}
		}

		count, ids := g.IDs()
		for i := range n {
			for j := range n {
				if (ids[i] == ids[j]) != (reach[i][j] && reach[j][i]) {
					t.Fatalf("wrong components for %v: %v", edges, ids)
				}
			}
		}
		for _, e := range edges {
			if ids[e[0]] > ids[e[1]] {
				t.Fatalf("not in topological order for %v: %v", edges, ids)
			}
		}
		groups := g.SCC()
		if len(groups) != count {
			t.Fatal(groups, count)
		}
		total := 0
		for id, group := range groups {
			total += len(group)
			if len(group) == 0 || !slices.IsSorted(group) {
				t.Fatal(groups)
			}
			for _, v := range group {
				if ids[v] != id {
					t.Fatal(groups, ids)
				}
			}
		}
		if total != n {
			t.Fatal(groups)
		}
	}
}
