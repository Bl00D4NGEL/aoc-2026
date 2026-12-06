package day05

import (
	"fmt"
	"maps"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 5)
	inputData = strings.ReplaceAll(inputData, "\n", "")

	operations, err := parseOperations(strings.Fields(inputData))
	if err != nil {
		return err
	}

	sums := make(map[int]struct{})
	for i1, o1 := range operations {
		for i2, o2 := range operations {
			for i3, o3 := range operations {
				x, err := o1(0)
				if err != nil {
					fmt.Println("error o1", i1, err, x, 0)
					return err
				}

				y, err := o2(x)
				if err != nil {
					fmt.Println("error o2", i2, err, y, x)
					return err
				}

				z, err := o3(y)
				if err != nil {
					fmt.Println("error o3", i3, err, z, y)
					return err
				}
				sums[z] = struct{}{}
			}
		}
	}

	totalSum := 0
	for sum := range maps.Keys(sums) {
		totalSum += sum
	}

	return totalSum
}
