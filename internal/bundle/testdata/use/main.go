package main

import (
	"fmt"

	alias "kyopro-go/internal/bundle/testdata/lib/a"
)

func main() {
	var s alias.Stack[int] // generic type
	s.Push(2)
	s.Push(3)
	w := alias.Wrapper{}
	w.Base.N = 7
	fmt.Println(s.Sum(), alias.Describe(), w.N)
}
