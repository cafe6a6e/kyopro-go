// Package dsu is a disjoint set union (union find).
//
// Port of AtCoder Library's dsu.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/dsu.hpp
package dsu

// DSU manages a partition of the vertices 0..n-1.
// Operations take amortized O(α(n)) time.
type DSU struct {
	// parentOrSize[i] is -(group size) if i is a leader, otherwise the parent of i.
	parentOrSize []int
}

// New returns a DSU of n vertices and no edges.
func New(n int) *DSU {
	p := make([]int, n)
	for i := range p {
		p[i] = -1
	}
	return &DSU{parentOrSize: p}
}

// Merge adds the edge (a, b) and returns the leader of the merged group.
func (d *DSU) Merge(a, b int) int {
	x, y := d.Leader(a), d.Leader(b)
	if x == y {
		return x
	}
	if -d.parentOrSize[x] < -d.parentOrSize[y] {
		x, y = y, x
	}
	d.parentOrSize[x] += d.parentOrSize[y]
	d.parentOrSize[y] = x
	return x
}

// Same reports whether a and b are connected.
func (d *DSU) Same(a, b int) bool {
	return d.Leader(a) == d.Leader(b)
}

// Leader returns the representative of the group containing a.
func (d *DSU) Leader(a int) int {
	if d.parentOrSize[a] < 0 {
		return a
	}
	d.parentOrSize[a] = d.Leader(d.parentOrSize[a])
	return d.parentOrSize[a]
}

// Size returns the size of the group containing a.
func (d *DSU) Size(a int) int {
	return -d.parentOrSize[d.Leader(a)]
}

// Groups returns the connected components in O(n).
// Vertices are ascending within a group, and groups are ordered by leader.
func (d *DSU) Groups() [][]int {
	members := make([][]int, len(d.parentOrSize))
	for i := range d.parentOrSize {
		l := d.Leader(i)
		members[l] = append(members[l], i)
	}
	groups := [][]int{}
	for _, m := range members {
		if len(m) > 0 {
			groups = append(groups, m)
		}
	}
	return groups
}
