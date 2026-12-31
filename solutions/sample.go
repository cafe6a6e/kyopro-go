// The template of "kp new". Edit it to your liking.
package main

import (
	"bufio"
	"fmt"
	"os"

	"kyopro-go/lib/input"
)

func main() {
	in := input.New(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var (
		n = in.Int()
	)

	fmt.Fprintln(out, n)
}
