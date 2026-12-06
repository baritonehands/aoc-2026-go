package day7

import (
	_ "embed"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
)

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	return 0
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
