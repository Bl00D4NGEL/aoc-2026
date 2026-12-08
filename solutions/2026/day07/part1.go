package day07

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

type AbsolutePosition [2]int

type RelativePosition struct {
	RelativeTo string
	Offset     [2]int
}

type BetweenPosition struct {
	Left  string
	Right string
}

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 7)
	lines := strings.Split(inputData, "\n")

	positionsByName := make(map[string][]any, len(lines))
	absolutePositions := make(map[string]AbsolutePosition, len(lines))

	parseCoordinate := func(s string) ([2]int, error) {
		left, right, ok := strings.Cut(s, ",")
		if !ok {
			return [2]int{}, fmt.Errorf("could not determine coordinate: %q", s)
		}
		leftNumber, err := strconv.Atoi(left)
		if err != nil {
			return [2]int{}, fmt.Errorf("failed to parse left number: %w", err)
		}
		rightNumber, err := strconv.Atoi(right)
		if err != nil {
			return [2]int{}, fmt.Errorf("failed to parse right number: %w", err)
		}

		return [2]int{leftNumber, rightNumber}, nil
	}

	for _, line := range lines {
		name, pos, ok := strings.Cut(line, " is ")
		if !ok {
			return fmt.Errorf("did not find position name: %q", line)
		}

		switch {
		case strings.Contains(pos, "between"):
			left, right, ok := strings.Cut(pos, "and")
			if !ok {
				return fmt.Errorf("could not determine left/right in between: %q", pos)
			}
			left = strings.ReplaceAll(left, "between", "")
			left = strings.TrimSpace(left)
			right = strings.TrimSpace(right)
			positionsByName[name] = append(positionsByName[name], BetweenPosition{Left: left, Right: right})
			break
		case strings.Contains(pos, "from"):
			offset, relativeTo, ok := strings.Cut(pos, "from")
			if !ok {
				return fmt.Errorf("could not determine offset: %q", pos)
			}
			offset = strings.TrimSpace(offset)
			parsedOffset, err := parseCoordinate(offset)
			if err != nil {
				return fmt.Errorf("could not parse offset: %w", err)
			}
			relativeTo = strings.TrimSpace(relativeTo)
			positionsByName[name] = append(positionsByName[name], RelativePosition{RelativeTo: relativeTo, Offset: parsedOffset})
			break
		case strings.Contains(pos, "at"):
			_, position, ok := strings.Cut(pos, "at")
			if !ok {
				return fmt.Errorf("could not determine offset: %q", pos)
			}
			position = strings.TrimSpace(position)
			parsedPosition, err := parseCoordinate(position)
			if err != nil {
				return fmt.Errorf("could not parse position: %w", err)
			}
			absolutePositions[name] = AbsolutePosition(parsedPosition)
			break
		default:
			return fmt.Errorf("failed to parse line: %q", pos)
		}
	}

	i := 0
	const MAX_ITERATIONS = 1000
	for {
		absoluteCountBefore := len(absolutePositions)
		solvedPositions := make([]string, 0, len(positionsByName))

		for name, positions := range positionsByName {
			for _, value := range positions {
				switch v := value.(type) {
				case RelativePosition:
					other, ok := absolutePositions[v.RelativeTo]
					if !ok {
						continue
					}

					absolutePositions[name] = AbsolutePosition([2]int{other[0] + v.Offset[0], other[1] + v.Offset[1]})
					solvedPositions = append(solvedPositions, name)

				case BetweenPosition:
					left, ok := absolutePositions[v.Left]
					if !ok {
						continue
					}

					right, ok := absolutePositions[v.Right]
					if !ok {
						continue
					}

					xSum := left[0] + right[0]
					if xSum%2 != 0 {
						return fmt.Errorf("expect between x sums to be even, got: %d", xSum)
					}

					ySum := left[1] + right[1]
					if ySum%2 != 0 {
						return fmt.Errorf("expect between x sums to be even, got: %d", ySum)
					}

					newPos := AbsolutePosition([2]int{xSum / 2, ySum / 2})
					absolutePositions[name] = newPos
					solvedPositions = append(solvedPositions, name)
				}
			}
		}

		for _, p := range solvedPositions {
			delete(positionsByName, p)
		}

		i++
		if i > MAX_ITERATIONS {
			fmt.Println("Max iterations reached, aborting")
			break
		}

		if absoluteCountBefore == len(absolutePositions) {
			break
		}
	}

	shovel, ok := absolutePositions["SHOVEL"]
	if !ok {
		return errors.New("did not find shovel")
	}

	return fmt.Sprintf("%d,%d", shovel[0], shovel[1])
}
