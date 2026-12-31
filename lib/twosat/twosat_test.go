package twosat

import (
	"math/rand/v2"
	"slices"
	"testing"
)

type clause struct {
	i int
	f bool
	j int
	g bool
}

func satisfies(clauses []clause, value func(int) bool) bool {
	for _, c := range clauses {
		if value(c.i) != c.f && value(c.j) != c.g {
			return false
		}
	}
	return true
}

func TestAgainstBruteForce(t *testing.T) {
	for range 20000 {
		n := 1 + rand.IntN(6)
		s := New(n)
		var clauses []clause
		for range rand.IntN(16) {
			c := clause{rand.IntN(n), rand.IntN(2) == 0, rand.IntN(n), rand.IntN(2) == 0}
			clauses = append(clauses, c)
			s.AddClause(c.i, c.f, c.j, c.g)
		}
		possible := false
		for set := range 1 << n {
			possible = possible || satisfies(clauses, func(i int) bool { return set>>i&1 == 1 })
		}

		values, ok := s.Solve()
		if ok != possible {
			t.Fatalf("ok = %v for %v", ok, clauses)
		}
		if ok && !satisfies(clauses, func(i int) bool { return values[i] }) {
			t.Fatalf("%v does not satisfy %v", values, clauses)
		}
	}
}

// The assignment is the one ACL returns: false where nothing forces a value.
func TestFreeVariables(t *testing.T) {
	values, ok := New(4).Solve()
	if !ok || !slices.Equal(values, make([]bool, 4)) {
		t.Fatal(values, ok)
	}
}

// Misuse must panic rather than give a wrong result.
func TestInvalid(t *testing.T) {
	s := New(2)
	for name, f := range map[string]func(){
		"AddClause(-1, ...)":     func() { s.AddClause(-1, true, 0, true) },
		"AddClause(..., n, ...)": func() { s.AddClause(0, true, 2, true) },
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
