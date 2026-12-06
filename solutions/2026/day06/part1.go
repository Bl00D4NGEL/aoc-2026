package day06

import (
	"fmt"
	"slices"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 6)
	connections, err := buildConnections(inputData)
	if err != nil {
		return err
	}

	for len(connections) > 1 {
		// find connections that don't have a connection on every side (i.e. border or corner)
		toRemove := make([]string, 0, len(connections))
		for k, v := range connections {
			if len(v) < 4 {
				toRemove = append(toRemove, k)
			}
		}

		if len(toRemove) == 0 {
			fmt.Println("Found nothing to remove, stopping")
			break
		}

		for _, k := range toRemove {
			// remove the key in the map AND any connections it may have
			connected := connections[k]
			delete(connections, k)
			for _, c := range connected {
				// remove the key from it's connected parts
				connections[c] = slices.DeleteFunc(connections[c], func(s string) bool {
					return s == k
				})
			}
		}
	}

	if len(connections) == 1 {
		for k := range connections {
			return k
		}
	}

	return fmt.Errorf("could not determine solution. %d connections left", len(connections))
}
