package day04

import (
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) secondPart() any {
	inputData := input.Read(2026, 4)
	inputData = strings.ReplaceAll(inputData, "\n", "")

	return shortestRepeatCount(inputData)
}
