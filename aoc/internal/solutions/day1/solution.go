package day1

import (
	_ "embed"
	"strconv"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
)

func parseLine(line string) (string, int) {
	n, _ := strconv.ParseInt(line[1:], 10, 64)
	return string(line[0]), int(n)
}

// 2025 problem, as a placeholder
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
		//fmt.Println(pos)

		part2 += zeros
		if pos == 0 {
			part1++
		}
	}
	return
}

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	part1, _ := impl(input)
	return part1
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	_, part2 := impl(input)
	return part2
})

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
