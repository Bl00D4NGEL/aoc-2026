package day02

import (
	"fmt"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 2)

	totalCost := 0
	// we always start at red and move from there
	currentPos := Red
	for _, targetPosS := range strings.Split(inputData, "") {
		targetPos, ok := positionsByString[targetPosS]
		if !ok {
			return fmt.Errorf("unknown target position: %q", targetPosS)
		}

		totalCost += currentPos.TripCost(targetPos)
		currentPos = targetPos
	}

	return totalCost
}
