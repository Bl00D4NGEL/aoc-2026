package day09

import (
	"fmt"
	"strings"
)

func (d *Day) firstPart() any {
	const MaxIterations = 1000

	for i := range MaxIterations {
		hasChanges := false

		for row, rows := range d.grid {
			for col, cell := range rows {
				if cell != CellDamaged {
					continue
				}

				cellCandidates := d.getCellCandidates(row, col)
				if len(cellCandidates) == 1 {
					candidate := cellCandidates[0]
					if cell != candidate {
						d.setCell(row, col, candidate)
						hasChanges = true
					}
				}
			}
		}

		if !hasChanges {
			fmt.Printf("No changes after %d iterations\n", i)
			break
		}
	}

	cost := 0
	for row, rows := range d.grid {
		for col, cell := range rows {
			cost += cell.Cost() * (1 + row + col*1000)
		}
	}

	return cost
}

func (d *Day) getCellCandidates(row, col int) []Cell {
	left := d.getCell(row, col-1)
	canConnectLeft := left.CanConnect(CellHorizontal, CellF, CellL)
	isLeftBlocked := left.IsBlocked(CellVertical, CellJ, Cell7)

	right := d.getCell(row, col+1)
	canConnectRight := right.CanConnect(CellHorizontal, CellJ, Cell7)
	isRightBlocked := right.IsBlocked(CellVertical, CellF, CellL)

	bottom := d.getCell(row+1, col)
	canConnectBottom := bottom.CanConnect(CellVertical, CellL, CellJ)
	isBottomBlocked := bottom.IsBlocked(CellHorizontal, CellF, Cell7)

	top := d.getCell(row-1, col)
	canConnectTop := top.CanConnect(CellVertical, Cell7, CellF)
	isTopBlocked := top.IsBlocked(CellHorizontal, CellL, CellJ)

	cellCandidates := make([]Cell, 0)
	if isLeftBlocked && isRightBlocked {
		cellCandidates = append(cellCandidates, CellVertical)
	} else if isLeftBlocked && isTopBlocked {
		cellCandidates = append(cellCandidates, CellF)
	} else if isLeftBlocked && isBottomBlocked {
		cellCandidates = append(cellCandidates, CellL)
	} else if isRightBlocked && isTopBlocked {
		cellCandidates = append(cellCandidates, Cell7)
	} else if isRightBlocked && isBottomBlocked {
		cellCandidates = append(cellCandidates, CellJ)
	} else if isTopBlocked && isBottomBlocked {
		cellCandidates = append(cellCandidates, CellHorizontal)
	}

	if len(cellCandidates) == 0 {
		if canConnectLeft && canConnectRight {
			cellCandidates = append(cellCandidates, CellHorizontal)
		} else if canConnectLeft && canConnectTop {
			cellCandidates = append(cellCandidates, CellJ)
		} else if canConnectLeft && canConnectBottom {
			cellCandidates = append(cellCandidates, Cell7)
		} else if canConnectRight && canConnectTop {
			cellCandidates = append(cellCandidates, CellL)
		} else if canConnectRight && canConnectBottom {
			cellCandidates = append(cellCandidates, CellF)
		} else if canConnectTop && canConnectBottom {
			cellCandidates = append(cellCandidates, CellVertical)
		}
	}

	return cellCandidates
}

func printGrid(grid [][]Cell) {
	for _, row := range grid {
		builder := strings.Builder{}
		for _, cell := range row {
			builder.WriteString(cell.String())
		}
		fmt.Println(builder.String())
	}
}
