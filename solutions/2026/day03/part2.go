package day03

import (
	"errors"
	"fmt"
)

type TreePosition [2]int

func (p TreePosition) DistanceTo(other TreePosition) int {
	rowDist := (p[0] - other[0])
	if rowDist < 0 {
		rowDist = -rowDist
	}
	colDist := (p[1] - other[1])
	if colDist < 0 {
		colDist = -colDist
	}

	return rowDist + colDist
}

type TreeDistance struct {
	From, To TreePosition
	Distance int
}

func NewTreeDistance(from, to TreePosition) TreeDistance {
	return TreeDistance{
		From:     from,
		To:       to,
		Distance: from.DistanceTo(to),
	}
}

type TreeDistances []TreeDistance

func NewTreeDistances(treePositions []TreePosition) TreeDistances {
	treeDistances := make(TreeDistances, 0, len(treePositions)*len(treePositions))
	for i, from := range treePositions {
		for _, to := range treePositions[i:] {
			treeDistances = append(treeDistances, NewTreeDistance(from, to))
		}
	}

	return treeDistances
}

func (d TreeDistances) FindForPosition(treePosition TreePosition) TreeDistances {
	treeDistances := make(TreeDistances, 0, len(d))
	for _, currD := range d {
		if currD.From == treePosition {
			treeDistances = append(treeDistances, currD)
		}
	}

	return treeDistances
}

func (d *Day) secondPart() any {
	return errors.New("Could not solve")

	treeCount := 0
	treePositions := make([]TreePosition, 0)
	for row := range d.rows {
		for col := range d.cols {
			if d.isTreeCell(row, col) {
				treePositions = append(treePositions, TreePosition{row, col})
			}
			treeCount += d.treeSquaresAt(row, col)
		}
	}

	allTreeDistances := NewTreeDistances(treePositions)

	fmt.Println("Distances", allTreeDistances)

	for i, treePosition := range treePositions {
		// find tree candidates (row > currentRow)
		treeCandidates := make([]TreePosition, 0, len(treePositions))
		for _, candidate := range treePositions[i:] {
			if candidate[0] > treePosition[0] {
				treeCandidates = append(treeCandidates, candidate)
			}
		}
		fmt.Println("Found", len(treeCandidates), "candidates for position", treePosition)
		// we need at least three other corners to form a square
		if len(treeCandidates) < 3 {
			continue
		}

		// for the current position find other nodes with the same distance
		treeDistances := allTreeDistances.FindForPosition(treePosition)
		positionsByDistance := make(map[int][]TreePosition)
		for _, candidate := range treeDistances {
			if treePosition == candidate.To {
				continue
			}

			positionsByDistance[candidate.Distance] = append(positionsByDistance[candidate.Distance], candidate.To)
		}

		for distance, positions := range positionsByDistance {
			// we need at least 2 positions with the same distance
			if len(positions) < 2 {
				continue
			}

			// then take each of those positions and find a matching "outer" position with the same distance
			// where two positions need to find the same "outer" position

			// we grab two positions, get all their candidates and take the intersection between those
			// then we compare the distances of each of those outer positions with the picked two positions and check
			// if their distance is equal and equal to the "first" distance

			for i := range len(positions) - 1 {
				first := positions[i]

				for j := i + 1; j < len(positions); j++ {
					second := positions[j]

					candidates := make([]TreePosition, 0, len(positions[i:]))
					for _, candidate := range positions[i:] {
						if candidate[0] > first[0] && candidate[0] > second[0] {
							candidates = append(candidates, candidate)
						}
					}

					fmt.Println("Found", len(candidates), "shared candidates for first, second", first, second)
					for i, candidate := range candidates {
						fmt.Println("Candidate", i, candidate)

						firstDistance := candidate.DistanceTo(first)
						secondDistance := candidate.DistanceTo(second)
						fmt.Println("First distance", firstDistance, "Second distance", secondDistance, "Original distance", distance)
						if firstDistance != secondDistance || distance != firstDistance {
							continue
						}

						fmt.Println("It's a match!", treePosition, first, second, candidate)
						treeCount++
					}
				}
			}

			fmt.Println("distance", distance, "has", len(positions), "positions")
		}

		// treeCount += d.treeDiagonalSquaresAt(treePosition[0], treePosition[1])
	}

	return treeCount
}

func (d *Day) treeDiagonalSquaresAt(row, col int) int {
	if !d.isTreeCell(row, col) {
		return 0
	}

	// in order to determine the rotated square we need to look at the distances between trees
	// i.e. if a tree is located at 0, 3 (1) and forms a square with trees at 3, 0 (2) and 3, 6 (3) and 6, 3 (4)
	// then these distances need to be the same
	// (1) -> (2) +3 (-)+3
	// (1) -> (3) +3 +3
	// (2) -> (4) +3 +3
	// (3) -> (4) +3 (-)+3

	// however we can reduce the lookups by only looking at the trees *below* the current tree as
	// - a diagonal square will not place a tree on the same row
	// - any tree above the current one should have already been included by previous scans

	return 0
}
