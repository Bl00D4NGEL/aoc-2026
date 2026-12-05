package day01

import (
	"errors"
	"strconv"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 1)

	// collect counts of how often each line occurs
	numbers := make(map[string]int)
	for _, line := range strings.Split(inputData, "\n") {
		numbers[line]++
	}

	// find lines with highest counts
	result := 0
	for range 3 {
		// get highest count and store it's line
		currentHighest := -1
		var highestLine string
		for line, count := range numbers {
			if count > currentHighest {
				currentHighest = count
				highestLine = line
			}
		}

		if currentHighest == -1 {
			return errors.New("Could not determine highest digit")
		}

		h, err := strconv.Atoi(highestLine)
		if err != nil {
			return err
		}

		if result == 0 {
			result = h
		} else {
			result *= h
		}

		// set count to 0 so we don't count it again
		numbers[highestLine] = 0
	}

	return result
}
