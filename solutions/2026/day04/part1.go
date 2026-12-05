package day04

import (
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 4)

	sum := 0
	lines := strings.SplitSeq(inputData, "\n")
	for line := range lines {
		sum += shortestRepeatCount(line)
	}

	return sum
}

func shortestRepeatCount(line string) int {
	for i := range len(line) {
		if i == 0 {
			continue
		}

		if repeats(line[:i], line) {
			return i
		}
	}

	return len(line)
}

func repeats(substr, s string) bool {
	substrLen := len(substr)
	expected := make(map[int]byte, substrLen)
	for j := 0; j < len(s); j += substrLen {
		end := min(j+substrLen, len(s)) - j
		for i := range end {
			if s[j+i] == '?' {
				continue
			}

			if _, ok := expected[i]; !ok {
				expected[i] = s[j+i]
			}

			if (substr[i] == '?' && expected[i] != s[j+i]) || (substr[i] != '?' && s[j+i] != substr[i]) {
				return false
			}
		}
	}

	return true
}
