package a

import (
	str "strings"

	"kyopro-go/internal/bundle/testdata/lib/b"
)

type Number interface{ ~int | ~float64 }

type Stack[T Number] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Sum() (r T) {
	for _, v := range s.items {
		r += v
	}
	return r
}

type Base struct{ N int }

type Wrapper struct{ Base }

func Describe() string {
	w := Wrapper{Base: Base{N: b.One}}
	return str.Repeat(b.Join(), w.Base.N+1)
}

type UnusedType struct{}
