// Package input reads whitespace separated values, so that the whole input of
// a problem can be declared before the algorithm:
//
//	in := input.New(os.Stdin)
//	var (
//		n     = in.Int()
//		a     = in.Indexes(n)
//		edges = in.IndexMatrix(n-1, 2)
//	)
//
// The variables of a var block inside a function are read from top to bottom.
// Every method panics if the input ends early or a value cannot be parsed.
package input

import (
	"bufio"
	"io"
	"strconv"
)

// Reader reads words from an input stream.
type Reader struct {
	words *bufio.Scanner
}

// New returns a Reader of r. A word can be up to 64 MiB long.
func New(r io.Reader) *Reader {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 1<<16), 1<<26)
	s.Split(bufio.ScanWords)
	return &Reader{words: s}
}

// String reads one word.
func (r *Reader) String() string {
	if !r.words.Scan() {
		if err := r.words.Err(); err != nil {
			panic(err)
		}
		panic(io.ErrUnexpectedEOF)
	}
	return r.words.Text()
}

// Int reads an integer.
func (r *Reader) Int() int {
	v, err := strconv.Atoi(r.String())
	if err != nil {
		panic(err)
	}
	return v
}

// Index reads a 1-indexed number as a 0-indexed one, like Usize1 in Rust.
func (r *Reader) Index() int {
	return r.Int() - 1
}

// Float reads a floating point number.
func (r *Reader) Float() float64 {
	v, err := strconv.ParseFloat(r.String(), 64)
	if err != nil {
		panic(err)
	}
	return v
}

// Ints reads n integers.
func (r *Reader) Ints(n int) []int {
	return Slice(n, r.Int)
}

// Indexes reads n 1-indexed numbers as 0-indexed ones.
func (r *Reader) Indexes(n int) []int {
	return Slice(n, r.Index)
}

// Strings reads n words, such as the rows of a grid without spaces.
func (r *Reader) Strings(n int) []string {
	return Slice(n, r.String)
}

// Matrix reads h rows of w integers, such as queries or weighted edges.
func (r *Reader) Matrix(h, w int) [][]int {
	return Slice(h, func() []int { return r.Ints(w) })
}

// IndexMatrix is Matrix for 1-indexed numbers, such as the ends of edges.
func (r *Reader) IndexMatrix(h, w int) [][]int {
	return Slice(h, func() []int { return r.Indexes(w) })
}

// Slice calls read n times and collects the results.
func Slice[T any](n int, read func() T) []T {
	a := make([]T, n)
	for i := range a {
		a[i] = read()
	}
	return a
}
