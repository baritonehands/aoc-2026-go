package day1

import (
	_ "embed"
	"fmt"
	"strconv"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
)

func parseLine(line string) (string, int) {
	n, _ := strconv.ParseInt(line[1:], 10, 64)
	return string(line[0]), int(n)
}

func impl(lines []string) (part1, part2 int) {
	pos := 50
	part1 = 0
	part2 = 0
	for _, l := range lines {
		dir, n := parseLine(l)

		zeros := 0
		var nextNumber int
		if dir == "L" {
			if pos+n >= 100 {
				zeros = n / 100
				if pos+(n%100) >= 100 {
					zeros++
				}
			}
			nextNumber = pos - n
		} else {
			if pos-n > 0 {
				zeros = n / 100
				if pos-(n%100) <= 0 {
					zeros++
				}
			}
			nextNumber = pos + n
		}

		pos = (nextNumber%100 + 100) % 100
		fmt.Println(pos)

		part2 += zeros
		if pos == 0 {
			part1++
		}
	}
	return
}

//go:embed input.txt
var Input string

var Part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	part1, _ := impl(input)
	return part1
})

var Part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	_, part2 := impl(input)
	return part2
})
