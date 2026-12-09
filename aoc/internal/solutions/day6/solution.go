package day6

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

func parseLine(line string) (int, []int) {
	segments := strings.Split(line, "-")
	from, _ := strconv.Atoi(segments[0])
	to := []int{}
	for _, s := range strings.Split(segments[1], ",") {
		n, _ := strconv.Atoi(s)
		to = append(to, n)
	}
	return from, to
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	graph := utils.NewDirectedGraph[int]()
	for _, line := range input {
		from, to := parseLine(line)
		graph.AddVertex(from)
		for _, n := range to {
			graph.AddEdge(from, n)
			graph.AddEdge(n, from)
		}
	}

	corners, cornerEdges := itx.From2(maps.All(graph.Vertices)).
		Filter(func(node int, edges []int) bool {
			return len(edges) == 2
		}).Collect()
	cornerPaths := [][][]int{}
	cornerSeen := []utils.Set[int]{}
	lastIterSeen := map[int]int64{}
	for i, corner := range corners {
		cornerPaths = append(cornerPaths, [][]int{{corner}})
		cornerSeen = append(cornerSeen, utils.NewSet[int](corner))
		fmt.Println(corner, cornerEdges[i])
	}

	// Walk from all 4 corners at once. If they reach a place where all
	// 4 paths end in the same number, it's the middle.

	count := 0
	maxCount := int(math.Pow(float64(len(graph.Vertices)), 0.5))
	for {

		n, _, found := itx.From2(maps.All(lastIterSeen)).
			Find(func(n int, cnt int64) bool {
				return cnt == 4
			})
		if found {
			fmt.Println(lastIterSeen)
			return n
		}

		if count >= maxCount {
			return -1
		}

		clear(lastIterSeen)
		for cornerIdx, paths := range cornerPaths {
			nextPaths := make([][]int, 0, len(paths))
			for _, path := range paths {
				last := path[len(path)-1]
				edges := graph.Vertices[last]

				for _, edge := range edges {
					if !cornerSeen[cornerIdx].Contains(edge) {
						nextPath := slices.Clone(path)
						cornerSeen[cornerIdx].Add(edge)
						lastIterSeen[edge]++
						nextPath = append(nextPath, edge)
						nextPaths = append(nextPaths, nextPath)
					}
				}
			}
			cornerPaths[cornerIdx] = nextPaths
		}

		count++
	}
	return -1
})

type part2Grid [][]int

func (p part2Grid) String() string {
	lines := make([]string, 0, len(p)+1)
	header := make([]string, 0, len(p)+1)
	for ci := range p[0] {
		header = append(header, fmt.Sprintf("C%03d", ci))
	}
	lines = append(lines, "    "+strings.Join(header, " "))
	for ri, row := range p {
		line := make([]string, 0, len(row)+1)
		line = append(line, fmt.Sprintf("R%02d", ri))
		for _, cell := range row {
			line = append(line, fmt.Sprintf("%4d", cell))
		}
		lines = append(lines, strings.Join(line, " "))
	}
	return strings.Join(lines, "\n")
}

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	graph := utils.NewDirectedGraph[int]()
	for _, line := range input {
		from, to := parseLine(line)
		graph.AddVertex(from)
		for _, n := range to {
			graph.AddEdge(from, n)
			graph.AddEdge(n, from)
		}
	}

	corners, _ := itx.From2(maps.All(graph.Vertices)).
		Filter(func(node int, edges []int) bool {
			return len(edges) == 2
		}).Collect()
	fmt.Println(corners)

	slices.Sort(corners)

	width := int(math.Pow(float64(len(graph.Vertices)), 0.5))
	grid := part2Grid{}
	for range width {
		grid = append(grid, make([]int, width))
	}
	grid[0][0] = corners[0]

	edges := utils.Set[int]{}
	middles := utils.Set[int]{}
	cornerSet := utils.Set[int]{}
	for k, v := range graph.Vertices {
		if len(v) == 3 {
			edges.Add(k)
		} else if len(v) == 4 {
			middles.Add(k)
		} else {
			cornerSet.Add(k)
		}
	}

	var findVertex = func(vSet utils.Set[int], p utils.Point) int {
		taken := utils.Set[int]{}
		candidates := utils.Set[int]{}
		for _, neighbor := range p.OrthogonalNeighbors(width-1, width-1, true) {
			if grid[neighbor.Y][neighbor.X] != 0 {
				taken.Add(grid[neighbor.Y][neighbor.X])
				for _, candidate := range graph.Vertices[grid[neighbor.Y][neighbor.X]] {
					if vSet.Contains(candidate) {
						candidates.Add(candidate)
					}
				}
			}
		}

		bestMatch := -1
		bestMatchLen := -1
		// Intersect the graph vertices with neighbors until we find the best match
		for _, value := range slices.Sorted(candidates.Seq()) {
			targets := utils.SeqSet(slices.Values(graph.Vertices[value])).Intersection(taken)
			if len(targets) > 0 {
				if bestMatch == -1 || bestMatchLen < len(targets) {
					bestMatch = value
					bestMatchLen = len(targets)
				}
			}
		}

		return bestMatch
	}

	// Incrementally fill the grid
	for y := range width {
		for x := range width {
			if grid[y][x] == 0 {
				cur := utils.Point{x, y}
				val := -1
				if (y == width-1 && x == 0) ||
					(x == width-1 && y == 0) ||
					(y == width-1 && x == width-1) {
					val = findVertex(cornerSet, cur)
					delete(cornerSet, val)
				} else if y == 0 || x == 0 || y == width-1 || x == width-1 {
					val = findVertex(edges, cur)
					delete(edges, val)
				} else {
					val = findVertex(middles, cur)
					delete(middles, val)
				}
				grid[y][x] = val
			}
		}
	}
	ctx.Println(grid.String())

	ctx.Println("Based on given coordinates, mine are mirrored over both X and Y")
	ctx.Println("#2026 vs #2: X-4 (29-4) and Y-18 (59-18)")
	ctx.Println("Part2 (33,41)")

	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
