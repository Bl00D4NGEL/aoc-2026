package day09

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/registry"
	"github.com/AnasImloul/aoc-go/pkg/solver"
)

type Cell int

const (
	CellUnknown Cell = iota
	CellObstructed
	CellDamaged
	CellVertical
	CellHorizontal
	CellF
	Cell7
	CellL
	CellJ
)

func (c Cell) String() string {
	switch c {
	case Cell7:
		return "7"
	case CellDamaged:
		return "."
	case CellF:
		return "F"
	case CellHorizontal:
		return "-"
	case CellJ:
		return "J"
	case CellL:
		return "L"
	case CellObstructed:
		return "#"
	case CellVertical:
		return "|"
	case CellUnknown:
		return "?"
	default:
		panic(fmt.Sprintf("unexpected cell value: %#v", c))
	}
}

func (c Cell) IsBlocked(blockingCells ...Cell) bool {
	if c == CellUnknown || c == CellObstructed {
		return true
	}

	return slices.Contains(blockingCells, c)
}

func (c Cell) CanConnect(connectableCells ...Cell) bool {
	if c == CellUnknown || c == CellObstructed {
		return false
	}

	return slices.Contains(connectableCells, c)
}

func (c Cell) Cost() int {
	switch c {
	case Cell7:
		return 7
	case CellF:
		return 5
	case CellHorizontal:
		return 3
	case CellJ:
		return 13
	case CellL:
		return 11
	case CellVertical:
		return 2
	case CellObstructed:
		return 0
	case CellUnknown:
		return 0
	case CellDamaged:
		return 0
	default:
		panic(fmt.Sprintf("unexpected cell value: %#v", c))
	}
}

type Day struct {
	solver.Base
	grid [][]Cell
	rows int
	cols int
}

var Solver = &Day{
	Base: solver.Base{
		Year: 2026,
		Day:  9,
	},
}

func init() {
	Solver.FirstPart = Solver.firstPart
	Solver.SecondPart = Solver.secondPart
	Solver.ParseFunc = Solver.parse
	registry.Register(2026, 9, Solver)
}

func (d *Day) parse(input string) error {
	lines := strings.Split(input, "\n")
	// Remove empty string at the end if input ends with newline
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	d.rows = len(lines)
	if d.rows > 0 {
		d.cols = len(lines[0])
	}

	// Convert []string to [][]byte
	d.grid = make([][]Cell, d.rows)
	for i, line := range lines {
		row := make([]Cell, d.cols)
		for j, c := range line {
			switch c {
			case '#':
				row[j] = CellObstructed
			case '.':
				row[j] = CellDamaged
			case '|':
				row[j] = CellVertical
			case '-':
				row[j] = CellHorizontal
			case 'F':
				row[j] = CellF
			case '7':
				row[j] = Cell7
			case 'J':
				row[j] = CellJ
			case 'L':
				row[j] = CellL
			default:
				return fmt.Errorf("unknown value: %q", c)
			}
		}

		d.grid[i] = row
	}
	return nil
}

func (d *Day) inBounds(row, col int) bool {
	return row >= 0 && row < d.rows && col >= 0 && col < d.cols
}

func (d *Day) getCell(row, col int) Cell {
	if !d.inBounds(row, col) {
		return CellUnknown
	}
	return d.grid[row][col]
}

func (d *Day) setCell(row, col int, value Cell) {
	if !d.inBounds(row, col) {
		return
	}
	d.grid[row][col] = value
}
