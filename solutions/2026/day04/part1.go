package day04

import (
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 4)

	sum := 0
	lines := strings.Split(inputData, "\n")
	for _, line := range lines {
		sum += shortestRepeatCount(line)
	}

	return sum
}

func shortestRepeatCount(line string) int {
	// if the entire string is ? we will assume a "cost" of 1
	if strings.Trim(line, "?") == "" {
		return 1
	}

	for i := range len(line) {
		if i == 0 {
			continue
		}

		for _, substr := range createPermutations(line[:i]) {
			if repeats(substr, line) {
				return i
			}
		}
	}

	return len(line)
}

func repeats(substr, s string) bool {
	parts := make([]string, 0, len(s))
	substrLen := len(substr)
	for j := 0; j < len(s); j += substrLen {
		if j+substrLen > len(s) {
			parts = append(parts, s[j:])
		} else {
			parts = append(parts, s[j:j+substrLen])
		}
	}

	for _, part := range parts {
		for i := range len(part) {
			if part[i] == '?' {
				continue
			}

			if part[i] != substr[i] {
				return false
			}
		}
	}

	return true
}

func createPermutations(s string) []string {
	if !strings.Contains(s, "?") {
		return []string{s}
	}

	before, after, found := strings.Cut(s, "?")
	if !found {
		return []string{s}
	}

	var beforePerms []string
	var afterPerms []string

	if strings.Contains(before, "?") {
		beforePerms = createPermutations(before)
	} else {
		beforePerms = append(beforePerms, before)
	}

	if strings.Contains(after, "?") {
		afterPerms = createPermutations(after)
	} else {
		afterPerms = append(afterPerms, after)
	}

	p := make([]string, 0, len(beforePerms)*len(afterPerms))
	for _, v := range "roygbv" {
		for _, beforePerm := range beforePerms {
			for _, afterPerm := range afterPerms {
				p = append(p, strings.Join([]string{beforePerm, string(v), afterPerm}, ""))
			}
		}
	}

	return p
}
