package day03

func (d *Day) firstPart() any {
	treeCount := 0
	for row := range d.rows {
		for col := range d.cols {
			treeCount += d.treeSquaresAt(row, col)
		}
	}

	return treeCount
}

func (d *Day) treeSquaresAt(row, col int) int {
	if !d.isTreeCell(row, col) {
		return 0
	}

	// check if there's a tree in the same row
	// i.e. #....# < this
	outerCols := make([]int, 0, d.cols-col)
	// start at <col> + 1 to reduce lookup count
	for outerCol := col + 1; outerCol < d.cols; outerCol++ {
		if d.isTreeCell(row, outerCol) {
			outerCols = append(outerCols, outerCol)
		}
	}

	if len(outerCols) == 0 {
		return 0
	}

	// check if there's a tree in the same column
	// i.e.
	// #
	// .
	// # < this
	outerRows := make([]int, 0, d.rows-row)
	// start at <row> + 1 to reduce lookup count
	for outerRow := row + 1; outerRow < d.rows; outerRow++ {
		if d.isTreeCell(outerRow, col) {
			outerRows = append(outerRows, outerRow)
		}
	}

	if len(outerRows) == 0 {
		return 0
	}

	// check there's tree at lower right
	// i.e.
	// #..#
	// ....
	// #..# < this
	treeCount := 0
	for _, outerRow := range outerRows {
		for _, outerCol := range outerCols {
			if !d.isTreeCell(outerRow, outerCol) {
				continue
			}

			rowDist := outerRow - row
			colDist := outerCol - col
			// distances need to equal otherwise it's not a square
			if rowDist != colDist {
				continue
			}

			treeCount++
		}
	}

	return treeCount
}
