package day05

import (
	"fmt"
	"maps"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) secondPart() any {
	inputData := input.Read(2026, 5)
	inputData = strings.ReplaceAll(inputData, "\n", "")

	operations, err := parseOperations(strings.Fields(inputData))
	if err != nil {
		return err
	}

	const MAX = 9999
	for i, operation := range operations {
		operations[i] = func(i int) (int, error) {
			x, err := operation(i)
			if err != nil {
				return 0, err
			}

			if x > MAX {
				return i, nil
			}

			return x, nil
		}
	}

	sums := make(map[int]struct{})
	sums[0] = struct{}{}

	for {
		lenBeforeOperations := len(sums)
		for i, o := range operations {
			for sum := range sums {
				x, err := o(sum)
				if err != nil {
					fmt.Println("error o", i, err, x, sum)
					return err
				}
				sums[x] = struct{}{}
			}
		}

		if len(sums) == lenBeforeOperations {
			break
		}
	}

	totalSum := 0
	for sum := range maps.Keys(sums) {
		totalSum += sum
	}

	return totalSum
}
