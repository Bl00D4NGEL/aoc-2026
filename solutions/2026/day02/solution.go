package day02

import (
	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Position int

const (
	Red Position = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

func (p Position) TripCost(other Position) int {
	// if target == current we need to make a round trip
	if other == p {
		return roundTripCost
	}

	currentCost := other - p
	// if target is "before" current pos we need to make a round trip
	if currentCost < 0 {
		currentCost += roundTripCost
	}

	return int(currentCost)
}

var positionsByString = map[string]Position{
	"r": Red,
	"o": Orange,
	"y": Yellow,
	"g": Green,
	"b": Blue,
	"v": Violet,
}

const roundTripCost = 6

type Day struct {
	solver.Base
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  2,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 2, Solver)
}
