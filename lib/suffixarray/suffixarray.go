// Package suffixarray builds suffix arrays with SA-IS and LCP arrays with
// Kasai's algorithm.
//
// Port of parts of AtCoder Library's string.hpp (CC0):
// https://github.com/atcoder/ac-library/blob/master/atcoder/string.hpp
package suffixarray

import "slices"

// Below this length, sorting the suffixes directly is used.
const naiveLimit = 10

// New returns the start positions of the suffixes of the bytes of s in
// lexicographical order. It takes O(len(s)) time.
func New(s string) []int {
	v := make([]int, len(s))
	for i := range v {
		v[i] = int(s[i])
	}
	return sais(v, 255)
}

// FromInts is New for integers. Every value must be in [0, upper].
// It takes O(len(s)+upper) time.
func FromInts(s []int, upper int) []int {
	for _, x := range s {
		if x < 0 || x > upper {
			panic("suffixarray: value is out of range")
		}
	}
	return sais(s, upper)
}

// LCP returns the lengths of the longest common prefixes of neighbours in the
// suffix array sa of s: element i is for the suffixes sa[i] and sa[i+1].
// It takes O(len(s)) time.
func LCP(s string, sa []int) []int {
	if len(s) != len(sa) {
		panic("suffixarray: length mismatch")
	}
	if len(s) == 0 {
		return []int{}
	}
	n := len(s)
	rank := make([]int, n)
	for i, p := range sa {
		rank[p] = i
	}
	lcp := make([]int, n-1)
	h := 0
	for i := range n {
		if h > 0 {
			h--
		}
		if rank[i] == 0 {
			continue
		}
		j := sa[rank[i]-1]
		for j+h < n && i+h < n && s[j+h] == s[i+h] {
			h++
		}
		lcp[rank[i]-1] = h
	}
	return lcp
}

func naive(s []int) []int {
	sa := make([]int, len(s))
	for i := range sa {
		sa[i] = i
	}
	slices.SortFunc(sa, func(l, r int) int { return slices.Compare(s[l:], s[r:]) })
	return sa
}

// sais sorts the suffixes of s, whose values are in [0, upper], by induced
// sorting from the leftmost S-type (LMS) positions.
func sais(s []int, upper int) []int {
	n := len(s)
	if n < naiveLimit {
		return naive(s)
	}

	sa := make([]int, n)
	// isS[i] reports whether suffix i is smaller than suffix i+1.
	isS := make([]bool, n)
	for i := n - 2; i >= 0; i-- {
		if s[i] == s[i+1] {
			isS[i] = isS[i+1]
		} else {
			isS[i] = s[i] < s[i+1]
		}
	}
	// Bucket boundaries of the L-type and S-type suffixes of each value.
	sumL, sumS := make([]int, upper+1), make([]int, upper+1)
	for i := range n {
		if !isS[i] {
			sumS[s[i]]++
		} else {
			sumL[s[i]+1]++
		}
	}
	for i := 0; i <= upper; i++ {
		sumS[i] += sumL[i]
		if i < upper {
			sumL[i+1] += sumS[i]
		}
	}

	buf := make([]int, upper+1)
	induce := func(lms []int) {
		for i := range sa {
			sa[i] = -1
		}
		copy(buf, sumS)
		for _, d := range lms {
			sa[buf[s[d]]] = d
			buf[s[d]]++
		}
		copy(buf, sumL)
		sa[buf[s[n-1]]] = n - 1
		buf[s[n-1]]++
		for i := range n {
			if v := sa[i]; v >= 1 && !isS[v-1] {
				sa[buf[s[v-1]]] = v - 1
				buf[s[v-1]]++
			}
		}
		copy(buf, sumL)
		for i := n - 1; i >= 0; i-- {
			if v := sa[i]; v >= 1 && isS[v-1] {
				buf[s[v-1]+1]--
				sa[buf[s[v-1]+1]] = v - 1
			}
		}
	}

	// lmsIndex numbers the LMS positions from left to right.
	lmsIndex := make([]int, n+1)
	for i := range lmsIndex {
		lmsIndex[i] = -1
	}
	var lms []int
	for i := 1; i < n; i++ {
		if !isS[i-1] && isS[i] {
			lmsIndex[i] = len(lms)
			lms = append(lms, i)
		}
	}
	induce(lms)
	m := len(lms)
	if m == 0 {
		return sa
	}

	// Name the LMS substrings and recurse to order the LMS suffixes.
	sorted := make([]int, 0, m)
	for _, v := range sa {
		if lmsIndex[v] != -1 {
			sorted = append(sorted, v)
		}
	}
	end := func(p int) int {
		if i := lmsIndex[p] + 1; i < m {
			return lms[i]
		}
		return n
	}
	names := make([]int, m)
	name := 0
	for i := 1; i < m; i++ {
		l, r := sorted[i-1], sorted[i]
		endL, endR := end(l), end(r)
		same := endL-l == endR-r
		if same {
			for l < endL && s[l] == s[r] {
				l++
				r++
			}
			same = l != n && s[l] == s[r]
		}
		if !same {
			name++
		}
		names[lmsIndex[sorted[i]]] = name
	}
	for i, j := range sais(names, name) {
		sorted[i] = lms[j]
	}
	induce(sorted)
	return sa
}
