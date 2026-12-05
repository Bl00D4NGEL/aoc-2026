package day02

import (
	"fmt"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) secondPart() any {
	inputData := input.Read(2026, 2)

	totalCost := 0
	// we always start at red and move from there
	currentPos := Red

	positionCountsS := make(map[string]int, len(positionsByString))
	for _, targetPosS := range strings.Split(inputData, "") {
		positionCountsS[targetPosS]++
	}

	positionCounts := make(map[Position]int, len(positionsByString))
	for targetPosS, count := range positionCountsS {
		targetPos, ok := positionsByString[targetPosS]
		if !ok {
			return fmt.Errorf("unknown target position: %q", targetPosS)
		}

		positionCounts[targetPos] = count
	}

	// the "highest" cost to travel would be r -> v -> b -> g -> y -> o
	// since each step has a cost of 5
	highestCostRoute := []Position{Red, Violet, Blue, Green, Yellow, Orange}
	for _, targetPos := range highestCostRoute {
		count, ok := positionCounts[targetPos]
		if !ok || count == 0 {
			continue
		}

		totalCost += currentPos.TripCost(targetPos)
		currentPos = targetPos

		if count > 1 {
			totalCost += (count - 1) * roundTripCost
		}
	}

	return totalCost
}
