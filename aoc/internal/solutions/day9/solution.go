package day9

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

var connections = map[string][]utils.Point{
	"F": {{0, 1}, {1, 0}},
	"7": {{0, 1}, {-1, 0}},
	"L": {{0, -1}, {1, 0}},
	"J": {{0, -1}, {1, 0}},
	"-": {{1, 0}, {-1, 0}},
	"|": {{0, -1}, {0, 1}},
}

type sparseGrid struct {
	taken      map[utils.Point]string
	maxX, maxY int
}

func (s sparseGrid) String() string {
	lines := make([]string, 0, s.maxY)
	for y := range s.maxY {
		line := make([]string, 0, s.maxX)
		line = append(line, fmt.Sprintf("Y%02d", y))
		for x := range s.maxX {
			if cell, found := s.taken[utils.Point{X: x, Y: y}]; found {
				line = append(line, fmt.Sprintf("%v", cell))
			} else {
				line = append(line, ".")
			}
		}
		lines = append(lines, strings.Join(line, " "))
	}
	return strings.Join(lines, "\n")
}

func isConnectable(grid sparseGrid, p1, p2 utils.Point, possibleValue string) bool {
	// We know p1 is empty
	cell2, found2 := grid.taken[p2]
	// Points overlap
	cell1Neighbors := utils.SeqSet(itx.FromSlice(connections[possibleValue]).Map(p1.Add).Seq())
	if !found2 {
		return cell1Neighbors.Contains(p2)
	}
	cell2Neighbors := utils.SeqSet(itx.FromSlice(connections[cell2]).Map(p2.Add).Seq())
	fmt.Println("connectable", p1, possibleValue, cell1Neighbors, p2, cell2, cell2Neighbors)
	return cell1Neighbors.Contains(p2) && cell2Neighbors.Contains(p1)
}

func possibilities(grid sparseGrid, p utils.Point) []string {
	if _, found := grid.taken[p]; found {
		return []string{}
	}

	ret := []string{}
	for possibleCell, points := range connections {
		if it.All(itx.FromSlice(points).Map(func(nDelta utils.Point) bool {
			neighbor := p.Add(nDelta)
			if neighbor.X < 0 || neighbor.Y < 0 || neighbor.X >= grid.maxX || neighbor.Y >= grid.maxY {
				return false
			}
			fmt.Println("possibilities", possibleCell, p, neighbor)
			return isConnectable(grid, p, neighbor, possibleCell)
		}).Seq()) {
			fmt.Println("adding", possibleCell)
			ret = append(ret, possibleCell)
		}
	}
	return ret
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	grid := sparseGrid{
		taken: make(map[utils.Point]string),
		maxY:  len(input),
		maxX:  len(input[0]),
	}

	for y, line := range input {
		for x := range line {
			if line[x] != '.' {
				grid.taken[utils.Point{X: x, Y: y}] = line[x : x+1]
			}
			if x == 0 && y == 0 {
				grid.taken[utils.Point{X: x, Y: y}] = "F"
			} else if x == 0 && y == len(input)-1 {
				grid.taken[utils.Point{X: x, Y: y}] = "L"
			} else if x == len(input)-1 && y == 0 {
				grid.taken[utils.Point{X: x, Y: y}] = "7"
			} else if x == len(input)-1 && y == len(input)-1 {
				grid.taken[utils.Point{X: x, Y: y}] = "J"
			}
		}
	}

	// Deduce traces
	changed := true
	for range 100 {
		if !changed {
			break
		}

		changed = false
		for y := range grid.maxY {
			for x := range grid.maxX {
				p := utils.Point{X: x, Y: y}

				chars := possibilities(grid, p)
				fmt.Println("all possibilities", p, chars)
				if len(chars) == 1 {
					grid.taken[p] = chars[0]
					changed = true
				}
			}
		}
	}

	fmt.Println(possibilities(grid, utils.Point{X: 1, Y: 0}))

	ctx.Println(grid)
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
