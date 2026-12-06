package day06

import (
	"errors"
	"fmt"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) secondPart() any {
	inputData := input.Read(2026, 6)
	connections, err := buildConnections(inputData)
	if err != nil {
		return err
	}

	corners := make([]string, 0, 4)
	for path, conns := range connections {
		if len(conns) == 2 {
			corners = append(corners, path)
		}
	}

	fmt.Println("corners", corners)

	// find the connections with only *2* more connections, they are the corners
	// then take those two connections and find their common connection
	// example: 4 has 9, 1, then 9 and 1 share 6
	// then we know that 4, 9, 1, 6 share a sqaure
	// repeat for 9, 6 (or 1, 6) until we reach a connection that
	// again only has two connections so we know we reached another corner

	// tried to for too long, couldn't get the "connection" / "build grid logic" to work so I'll give up here..

	return errors.New("not solved")
}
