package day08

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/AnasImloul/aoc-go/pkg/input"
)

func (d *Day) firstPart() any {
	inputData := input.Read(2026, 8)
	lines := strings.Split(inputData, "\n")

	if len(lines) < 3 {
		return errors.New("input must have at least three lines")
	}
	seed := lines[0][len("Seed: "):]
	pwStart, err := strconv.Atoi(lines[1][len("Password start: "):])
	if err != nil {
		return fmt.Errorf("failed to parse password start: %w", err)
	}

	pwLen, err := strconv.Atoi(lines[2][len("Password length: "):])
	if err != nil {
		return fmt.Errorf("failed to parse password length: %w", err)
	}
	fmt.Printf("Seed: %q\nStart: %d, Len: %d\n", seed, pwStart, pwLen)

	const MAX_ITERATION = 1000
	characters := make(map[int]byte, pwStart+pwLen+100)
	for i, c := range seed {
		characters[i] = byte(c)
	}

	offset := len(seed)
	step := 0

	for i := range MAX_ITERATION {
		if i == 0 {
			continue
		}

		if offset > pwLen+pwStart {
			break
		}

		j := step + i - 1
		step++
		for range i {
			fmt.Println("j", j, "i", i, "step", step, "writing", characters[j], "into", offset)
			characters[offset] = characters[j]
			offset++
			j--
		}
	}

	password := ""
	for i := range pwLen {
		password += string(characters[pwStart+i-1])
	}

	return password
}
