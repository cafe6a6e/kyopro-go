// Sample solution: https://atcoder.jp/contests/practice2/tasks/practice2_a
package main

import (
	"bufio"
	"fmt"
	"os"

	"kyopro-go/lib/dsu"
	"kyopro-go/lib/input"
)

func main() {
	in := input.New(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var (
		n       = in.Int()
		q       = in.Int()
		queries = in.Matrix(q, 3) // t u v
	)

	d := dsu.New(n)
	for _, x := range queries {
		t, u, v := x[0], x[1], x[2]
		if t == 0 {
			d.Merge(u, v)
		} else if d.Same(u, v) {
			fmt.Fprintln(out, 1)
		} else {
			fmt.Fprintln(out, 0)
		}
	}
}
