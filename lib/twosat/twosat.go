// Package twosat solves 2-SAT: find boolean values of n variables that satisfy
// every clause of the form (x_i == f) || (x_j == g).
//
// Port of AtCoder Library's twosat.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/twosat.hpp
package twosat

import "kyopro-go/lib/scc"

// Solver holds the clauses over n variables.
type Solver struct {
	n int
	// Vertex 2i stands for x_i == false and 2i+1 for x_i == true, as in ACL.
	implications *scc.Graph
}

// New returns a Solver of n variables and no clauses.
func New(n int) *Solver {
	return &Solver{n: n, implications: scc.New(2 * n)}
}

// AddClause requires (x_i == f) || (x_j == g).
func (s *Solver) AddClause(i int, f bool, j int, g bool) {
	if i < 0 || i >= s.n || j < 0 || j >= s.n {
		panic("twosat: variable is out of range")
	}
	// If one side fails, the other one must hold.
	s.implications.AddEdge(literal(i, !f), literal(j, g))
	s.implications.AddEdge(literal(j, !g), literal(i, f))
}

func literal(i int, value bool) int {
	if value {
		return 2*i + 1
	}
	return 2 * i
}

// Solve returns values satisfying all clauses, or ok=false if there are none.
// It takes O(n+m) time for m clauses.
func (s *Solver) Solve() (values []bool, ok bool) {
	_, ids := s.implications.IDs()
	values = make([]bool, s.n)
	for i := range values {
		yes, no := ids[literal(i, true)], ids[literal(i, false)]
		if yes == no {
			return nil, false
		}
		// Take the literal that comes later in topological order.
		values[i] = yes > no
	}
	return values, true
}
