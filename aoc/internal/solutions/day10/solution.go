package day10

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
	pq "github.com/baritonehands/aoc-2026-go/aoc/internal/utils/priority_queue"
)

type Region struct {
	taken      map[utils.Point]string
	robots     []utils.Point
	shelters   []utils.Point
	xMax, yMax int
}

func (s Region) OrthogonalNeighbors(p utils.Point) []utils.Point {
	return itx.FromSlice(p.OrthogonalNeighbors(s.xMax, s.yMax, true)).
		Filter(func(p utils.Point) bool { return s.taken[p] != "#" }).
		Collect()
}

func (s Region) String() string {
	lines := make([]string, 0, s.yMax)
	for y := range s.yMax {
		line := make([]string, 0, s.xMax)
		line = append(line, fmt.Sprintf("Y%02d", y))
		for x := range s.xMax {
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

func parseRegion(lines []string) (Region, int) {
	ret := Region{taken: map[utils.Point]string{}}
	var y int
	var line string

	for y, line = range lines {
		if line == "" {
			break
		}

		ret.xMax = len(line)
		for x := range line {
			p := utils.Point{X: x, Y: y}
			ret.taken[p] = line[x : x+1]
			if ret.taken[p] == "@" {
				ret.robots = append(ret.robots, p)
			} else if ret.taken[p] == "S" {
				ret.shelters = append(ret.shelters, p)
			}
		}
	}
	ret.yMax = y
	return ret, y
}

func (r *Region) walkPath(cameFrom map[utils.Point]utils.Point, current utils.Point) []utils.Point {
	ret := []utils.Point{}
	for {
		if next, ok := cameFrom[current]; ok {
			current = next
			ret = append(ret, current)
		} else {
			break
		}
	}
	return ret
}

func findPath(r Region, robotIdx int) []utils.Point {
	start := r.robots[robotIdx]
	dest := r.shelters[robotIdx]
	fScore := map[utils.Point]int{start: math.MaxInt}
	fScoreFn := func(p utils.Point) int { return fScore[dest] + 1 }
	openSet := pq.NewQueue[int, utils.Point](fScoreFn, start)

	cameFrom := map[utils.Point]utils.Point{}
	gScore := map[utils.Point]int{start: 0}

	for {
		if openSet.Len() == 0 {
			panic("Shouldn't happen")
		}

		current := openSet.Peek()

		if current == dest {
			// Walk path
			path := r.walkPath(cameFrom, current)
			slices.Reverse(path)
			return append(path, current)
		} else {
			openSet.Poll()

			// For each neighbor of current
			for _, neighbor := range r.OrthogonalNeighbors(current) {
				g := gScore[current] + 1
				gState, found := gScore[neighbor]
				if !found || g < gState {
					cameFrom[neighbor] = current
					gScore[neighbor] = g
					fScore[neighbor] = g + 1
					openSet.Append(neighbor)
				}
			}
		}

	}

	panic("Shouldn't happen")
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	regions := []Region{}
	for idx := 0; idx < len(input); {
		region, size := parseRegion(input[idx:])
		regions = append(regions, region)
		idx += size + 1
		ctx.Println(region)
	}

	part1 := 1
	for idx, region := range regions {
		regionScore := 0
		for robotIdx := range region.robots {
			path := findPath(region, robotIdx)
			fmt.Println(idx, robotIdx, len(path)-1)
			regionScore += len(path) - 1
		}
		fmt.Println(idx, regionScore)
		part1 *= regionScore
	}

	return part1
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
