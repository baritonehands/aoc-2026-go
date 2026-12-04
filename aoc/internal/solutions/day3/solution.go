package day3

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/op"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

func parseInput(input []string) (utils.Set[utils.Point], int, int) {
	points := utils.Set[utils.Point]{}
	for y, line := range input {
		for x, char := range line {
			if char == '#' {
				points[utils.Point{x, y}] = struct{}{}
			}
		}
	}
	maxY := len(input) + 1
	maxX := len(input[0]) + 1
	return points, maxX, maxY
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	points, maxX, maxY := parseInput(input)

	count := 0
	for point := range points {
		for dxy := 1; dxy+point.X < maxX && dxy+point.Y < maxY; dxy++ {
			tr := utils.Point{point.X + dxy, point.Y}
			bl := utils.Point{point.X, point.Y + dxy}
			br := utils.Point{point.X + dxy, point.Y + dxy}

			if points.Contains(tr) && points.Contains(bl) && points.Contains(br) {
				count++
			}
		}
	}

	return count
})

type square [4]utils.Point

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	points, maxX, maxY := parseInput(input)
	// Extend range out twice as far to account for 45º rotation
	maxX = maxX * 2
	maxY = maxY * 2

	// Rotation logic saw many duplicates, so had to eliminate them
	seen := utils.Set[square]{}
	dupRotationData := map[int]int{}
	for point := range points {
		for dxy := 1; dxy+point.X < maxX && dxy+point.Y < maxY; dxy++ {
			tr := utils.Point{point.X + dxy, point.Y}
			bl := utils.Point{point.X, point.Y + dxy}
			br := utils.Point{point.X + dxy, point.Y + dxy}

			if points.Contains(tr) && points.Contains(bl) && points.Contains(br) {
				sqPoints := [4]utils.Point{point, tr, bl, br}
				slices.SortFunc(sqPoints[:], utils.PointCompareXY)
				seen[sqPoints] = struct{}{}
			}

			// Rotations, brute force, probably doing too much work
			for rot := 1; rot <= dxy; rot++ {
				tr := utils.Point{point.X + dxy - rot, point.Y + rot}
				bl := utils.Point{point.X - rot, point.Y + dxy - rot}
				br := utils.Point{bl.X + dxy - rot, bl.Y + rot}

				if points.Contains(tr) && points.Contains(bl) && points.Contains(br) {
					sqPoints := [4]utils.Point{point, tr, bl, br}
					slices.SortFunc(sqPoints[:], utils.PointCompareXY)
					if seen.Contains(sqPoints) {
						dupRotationData[rot]++
					}
					seen[sqPoints] = struct{}{}
				}
			}
		}
	}

	fmt.Println(dupRotationData)
	ctx.Println("Part2 Duplicates:", it.Fold(maps.Values(dupRotationData), op.Add, 0))
	return len(seen)
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
