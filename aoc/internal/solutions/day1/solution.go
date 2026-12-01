package day1

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strconv"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

// 2025 problem, as a placeholder
func impl(lines []string) (int, int) {
	nums := make([]int, len(lines))
	for _, l := range lines {
		n, _ := strconv.Atoi(l)
		nums = append(nums, n)
	}

	freq := utils.Frequencies(slices.Values(nums))

	all := []utils.Pair[int]{}
	for k, v := range freq {
		all = append(all, utils.Pair[int]{k, int(v)})
	}
	slices.SortFunc(all, func(a, b utils.Pair[int]) int {
		return cmp.Compare(-a.P2, -b.P2)
	})
	fmt.Println(all)
	ret := itx.FromSlice(all).Filter(func(p utils.Pair[int]) bool {
		return 0 != p.P1
	}).Take(3).Map(func(p utils.Pair[int]) int {
		return p.P1
	}).Collect()
	part1 := it.Fold(slices.Values(ret), func(agg int, v int) int {
		fmt.Println(v)
		return agg * v
	}, 1)
	fmt.Println(part1)

	slices.SortFunc(all, func(a, b utils.Pair[int]) int {
		return cmp.Compare(a.P2, b.P2)
	})
	ret2 := itx.FromSlice(all).Filter(func(p utils.Pair[int]) bool {
		return 0 != p.P1
	}).Take(3).Map(func(p utils.Pair[int]) int {
		return p.P1
	}).Collect()
	part2 := it.Fold(slices.Values(ret2), func(agg int, v int) int {
		fmt.Println(v)
		return agg * v
	}, 1)
	return part1, part2
}

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	part1, _ := impl(input)
	return int(part1)
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	_, part2 := impl(input)
	return int(part2)
})

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
