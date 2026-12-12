package day12

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
	pq "github.com/baritonehands/aoc-2026-go/aoc/internal/utils/priority_queue"
)

type Grid []string

type Room struct {
	recursive Grid
	mundane   Map
}

func (r *Room) OrthogonalNeighbors(p utils.Point) []utils.Point {
	//TODO implement me
	panic("implement me")
}

func (r *Room) Score(point utils.Point) int {
	//TODO implement me
	panic("implement me")
}

type Map struct {
	space, doors utils.Set[utils.Point]
	xMax, yMax   int
	paths        map[utils.Point]map[utils.Point]int
}

func (s *Map) OrthogonalNeighbors(p utils.Point) []utils.Point {
	return itx.FromSlice(p.OrthogonalNeighbors(s.xMax, s.yMax, true)).
		Filter(s.space.Contains).
		Collect()
}

func (s *Map) Score(point utils.Point) int {
	return 1
}

func (s Map) String() string {
	lines := make([]string, 0, s.yMax)
	for y := range s.yMax {
		line := make([]string, 0, s.xMax)
		//line = append(line, fmt.Sprintf("Y%02d", y))
		for x := range s.xMax {
			if s.space.Contains(utils.Point{X: x, Y: y}) {
				line = append(line, ".")
			} else {
				line = append(line, "#")
			}
		}
		lines = append(lines, strings.Join(line, " "))
	}
	return strings.Join(lines, "\n")
}

func walkPath(cameFrom map[utils.Point]utils.Point, current utils.Point) []utils.Point {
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

type Pathfinder interface {
	OrthogonalNeighbors(p utils.Point) []utils.Point
	Score(utils.Point) int
}

func findPath(pf Pathfinder, start, dest utils.Point) int {
	fScore := map[utils.Point]int{start: math.MaxInt}
	fScoreFn := func(p utils.Point) int { return fScore[dest] + pf.Score(p) }
	openSet := pq.NewQueue[int, utils.Point](fScoreFn, start)

	cameFrom := map[utils.Point]utils.Point{}
	gScore := map[utils.Point]int{start: 0}

	for {
		if openSet.Len() == 0 {
			break
		}

		current := openSet.Peek()

		if current == dest {
			// Walk path
			path := walkPath(cameFrom, current)
			return len(path) + 1
		} else {
			openSet.Poll()

			// For each neighbor of current
			for _, neighbor := range pf.OrthogonalNeighbors(current) {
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
	return -1
}

func (r *Map) findPaths() map[utils.Point]map[utils.Point]int {
	ret := make(map[utils.Point]map[utils.Point]int)
	for start := range r.doors {
		ret[start] = map[utils.Point]int{}
	}

	for start := range r.doors {
		for dest := range r.doors {
			if _, found := ret[start][dest]; dest == start || found {
				continue
			}

			pathLen := findPath(r, start, dest)
			if pathLen != -1 {
				ret[start][dest] = pathLen
			}
		}
	}
	return ret
}

func (g Grid) expandRecursive(allRooms map[string]Room) Expansion {
	ret := make([][]*Room, 0, len(g))
	for _, room := range g {
		retRow := make([]*Room, 0, len(room))
		for _, name := range room {
			curMap := allRooms[string(name)]
			retRow = append(retRow, &curMap)
		}
		ret = append(ret, retRow)
	}
	return ret
}

type Expansion [][]*Room

func (e Expansion) toGrid() Grid {
	ret := make([]string, 0, len(e)*5)
	for _, topRow := range e {
		// topRow = 0-4
		for row := range topRow[0].recursive {
			// row 0-4
			var dispRow strings.Builder
			for topCol := range topRow {
				// topCol = 0-4
				room := topRow[topCol]
				dispRow.WriteString(room.recursive[row])
			}
			ret = append(ret, dispRow.String())
		}
	}
	return ret
}

func parseGrid(lines []string) []string {
	grid := []string{}
	for _, line := range lines {
		if line == "" {
			break
		}

		grid = append(grid, line)
	}
	return grid
}

func parseRoom(lines []string) Room {
	recursive := parseGrid(lines)
	mundane := parseGrid(lines[len(recursive)+1:])
	mundaneMap := Map{
		space: utils.NewSet[utils.Point](),
		doors: utils.NewSet[utils.Point](),
		xMax:  len(mundane[0]),
		yMax:  len(mundane),
	}
	for y, row := range mundane {
		for x, cell := range row {
			if cell == '.' {
				mundaneMap.space.Add(utils.Point{x, y})
				if x == 0 || x == len(mundane)-1 || y == 0 || y == len(mundane)-1 {
					mundaneMap.doors.Add(utils.Point{x, y})
				}
			}
		}
	}
	mundaneMap.paths = mundaneMap.findPaths()
	return Room{recursive: recursive, mundane: mundaneMap}
}

func parseInput(lines []string) map[string]Room {
	var name string
	ret := map[string]Room{}
	for idx := 0; idx < len(lines); idx++ {
		line := lines[idx]
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "Room") {
			name = line[6:7]
		} else {
			ret[name] = parseRoom(lines[idx:])
			idx += len(ret[name].recursive)*2 + 1
		}
	}
	return ret
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	rooms := parseInput(input)
	startRoom := rooms["T"]
	disp := startRoom.recursive.expandRecursive(rooms).toGrid()
	for _, row := range disp {
		ctx.Println(row)
	}
	//exp2 := disp.expandRecursive(rooms).toGrid()
	//for _, row := range exp2 {
	//	ctx.Println(len(row), row)
	//}
	//exp3 := exp2.expandRecursive(rooms).toGrid()
	//for _, row := range exp3 {
	//	ctx.Println(len(row), row)
	//}
	fmt.Println("startRoom", startRoom.mundane)
	for name, room := range rooms {
		for start, paths := range room.mundane.paths {
			ctx.Println(name, start, paths)
		}
	}

	starts := utils.Set[utils.Point]{}
	ends := utils.Set[utils.Point]{}
	for topY, topRow := range startRoom.recursive {
		for topX, topCell := range topRow {
			mundane := rooms[string(topCell)].mundane
			fmt.Println("mundane", mundane)
			for y := range mundane.yMax {
				for x := range mundane.xMax {
					topP := utils.Point{
						topY*mundane.yMax + y,
						topX*mundane.xMax + x,
					}
					p := utils.Point{x, y}
					if topX == 0 && x == 0 && mundane.doors.Contains(p) {
						starts.Add(topP)
					} else if topX == mundane.xMax-1 && x == mundane.xMax-1 && mundane.doors.Contains(p) {
						ends.Add(topP)
					}
				}
			}
		}
	}
	ctx.Println(starts, ends)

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
