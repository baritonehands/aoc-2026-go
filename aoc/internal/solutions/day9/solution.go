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

var connections = map[string]utils.Set[utils.Point]{
	"F": utils.NewSet(utils.Point{0, 1}, utils.Point{1, 0}),
	"7": utils.NewSet(utils.Point{0, 1}, utils.Point{-1, 0}),
	"L": utils.NewSet(utils.Point{0, -1}, utils.Point{1, 0}),
	"J": utils.NewSet(utils.Point{0, -1}, utils.Point{-1, 0}),
	"-": utils.NewSet(utils.Point{1, 0}, utils.Point{-1, 0}),
	"|": utils.NewSet(utils.Point{0, -1}, utils.Point{0, 1}),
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

func pointsAdd(s utils.Set[utils.Point], p utils.Point) utils.Set[utils.Point] {
	return utils.SeqSet(itx.From(s.Seq()).Map(p.Add).Seq())
}

func isConnectable(grid sparseGrid, p1, p2 utils.Point, possibleValue string) bool {
	// We know p1 is empty
	cell2, found2 := grid.taken[p2]

	// Points overlap
	cell1Neighbors := pointsAdd(connections[possibleValue], p1)
	if !found2 {
		return (p2.X >= 0 && p2.Y >= 0 && p2.X < grid.maxX && p2.Y < grid.maxY)
	}
	if cell2 == "#" {
		return !cell1Neighbors.Contains(p2)
	}
	cell2Neighbors := pointsAdd(connections[cell2], p2)
	return (cell1Neighbors.Contains(p2) && cell2Neighbors.Contains(p1)) ||
		(!cell1Neighbors.Contains(p2) && !cell2Neighbors.Contains(p1))
}

func possibilities(grid sparseGrid, p utils.Point) []string {
	if _, found := grid.taken[p]; found {
		return []string{}
	}

	ret := []string{}
	for possibleCell, cDeltas := range connections {
		connection := pointsAdd(cDeltas, p)
		neighbors := p.OrthogonalNeighbors(grid.maxX, grid.maxY, true)

		allConnectable := it.All(itx.FromSlice(connection.Values()).Map(func(neighbor utils.Point) bool {
			return isConnectable(grid, p, neighbor, possibleCell)
		}).Seq())

		nonConnectingNeighbors := itx.FromSlice(neighbors).Exclude(connection.Contains).Collect()
		ncnNotConnectable := it.All(itx.FromSlice(nonConnectingNeighbors).Map(func(neighbor utils.Point) bool {
			cell, found := grid.taken[neighbor]
			neighborConnections := pointsAdd(connections[grid.taken[neighbor]], neighbor)
			return !found || cell == "#" || !neighborConnections.Contains(p)
		}))

		if allConnectable && ncnNotConnectable {
			ret = append(ret, possibleCell)
		}
	}

	return ret
}

func positionFactor(grid sparseGrid, p utils.Point) int {
	return 1 + p.Y + p.X*1000
}

var scores = map[string]int{
	"|": 2,
	"-": 3,
	"F": 5,
	"7": 7,
	"L": 11,
	"J": 13,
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
				if len(chars) == 1 {
					grid.taken[p] = chars[0]
					changed = true
				}
			}
		}
	}
	fmt.Println("Done deducing")

	ret := 0
	for point := range grid.taken {
		ch := grid.taken[point]
		score := scores[ch]
		ret += score * positionFactor(grid, point)
	}

	ctx.Println(grid)
	return ret
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
