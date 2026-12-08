package day08

import (
	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Day struct {
	solver.Base
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  8,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 8, Solver)
}
