package day05

import (
	"fmt"
	"strconv"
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
		Day:  5,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	registry.Register(2026, 5, Solver)
}

type OperationFn func(int) (int, error)

func parseOperations(fields []string) ([]OperationFn, error) {
	operations := make([]OperationFn, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimPrefix(field, "[")
		field = strings.TrimSuffix(field, "]")

		if field == "bksp" {
			operations = append(operations, func(i int) (int, error) {
				a := strconv.Itoa(i)
				a = a[:len(a)-1]
				if a == "" {
					a = "0"
				}

				return strconv.Atoi(a)
			})
		} else if field == "oct" {
			operations = append(operations, func(i int) (int, error) {
				a := strconv.FormatInt(int64(i), 8)

				return strconv.Atoi(a)
			})
		} else if strings.HasPrefix(field, "*") {
			if len(field) != 2 {
				return nil, fmt.Errorf("field has unexpected length. Expected %d got %d", 2, len(field))
			}

			multiplier, err := strconv.Atoi(string(field[1]))
			if err != nil {
				return nil, err
			}
			operations = append(operations, func(i int) (int, error) {
				return i * multiplier, nil
			})
		} else if strings.HasPrefix(field, "/") {
			if len(field) != 2 {
				return nil, fmt.Errorf("field has unexpected length. Expected %d got %d", 2, len(field))
			}

			divisor, err := strconv.Atoi(string(field[1]))
			if err != nil {
				return nil, err
			}
			operations = append(operations, func(i int) (int, error) {
				// we need to round down but luckily Go seems to always round down when dividing integers
				return i / divisor, nil
			})
		} else if len(field) == 1 {
			addend, err := strconv.Atoi(string(field[0]))
			if err != nil {
				return nil, err
			}

			operations = append(operations, func(i int) (int, error) {
				return i*10 + addend, nil
			})
		} else if len(field) == 4 {
			from := string(field[0])
			to := string(field[3])

			operations = append(operations, func(i int) (int, error) {
				a := strconv.Itoa(i)
				a = strings.ReplaceAll(a, from, to)

				return strconv.Atoi(a)
			})
		} else {
			return nil, fmt.Errorf("unable to parse operation: %q", field)
		}
	}

	return operations, nil
}
