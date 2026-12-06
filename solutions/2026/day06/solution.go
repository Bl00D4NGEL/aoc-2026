package day06

import (
	"fmt"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Day struct {
	solver.Base
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  6,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 6, Solver)
}

func buildConnections(inputData string) (map[string][]string, error) {
	connections := make(map[string][]string)
	for line := range strings.SplitSeq(inputData, "\n") {
		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("Line did not contain a dash: %q", line)
		}

		for part := range strings.SplitSeq(right, ",") {
			connections[left] = append(connections[left], part)
			connections[part] = append(connections[part], left)
		}
	}

	return connections, nil
}
