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
		queries = input.Slice(q, func() (x struct{ t, u, v int }) {
			x.t, x.u, x.v = in.Int(), in.Int(), in.Int()
			return
		})
	)

	d := dsu.New(n)
	for _, x := range queries {
		if x.t == 0 {
			d.Merge(x.u, x.v)
		} else if d.Same(x.u, x.v) {
			fmt.Fprintln(out, 1)
		} else {
			fmt.Fprintln(out, 0)
		}
	}
}
