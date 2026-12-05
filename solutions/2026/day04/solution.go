package day04

import (
	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Day struct {
	solver.Base
}

type BarcodeColor int

const (
	Red BarcodeColor = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	Unknown
)

var barcodeColorByString = map[string]BarcodeColor{
	"r": Red,
	"o": Orange,
	"y": Yellow,
	"g": Green,
	"b": Blue,
	"v": Violet,
	"?": Unknown,
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  4,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 4, Solver)
}
