package day07

import (
	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Day struct {
	solver.Base
	grid [][]byte
	rows int
	cols int
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  7,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 7, Solver)
}
