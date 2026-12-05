package day01

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) secondPart() any {
	inputData := input.Read(2026, 1)

	// collect counts of how often each line occurs
	numbers := make(map[string]int)
	for _, line := range strings.Split(inputData, "\n") {
		numbers[line]++
	}

	// find lines with lowest counts
	result := 0
	for range 3 {
		// get lowest count and store it's line
		currentLowest := math.MaxInt
		var lowestLine string
		for line, count := range numbers {
			if count < currentLowest {
				currentLowest = count
				lowestLine = line
			}
		}

		if currentLowest == -1 {
			return errors.New("Could not determine lowest digit")
		}

		h, err := strconv.Atoi(lowestLine)
		if err != nil {
			return err
		}

		if result == 0 {
			result = h
		} else {
			result *= h
		}

		// set count to math.MaxInt so we don't count it again
		numbers[lowestLine] = math.MaxInt
	}

	return result
}
