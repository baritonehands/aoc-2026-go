package day12

import (
	_ "embed"
	"fmt"
	"iter"
	"math"
	"slices"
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

var entryToPoint = map[utils.Point]utils.Point{
	utils.Point{X: 4, Y: 2}: {X: 1, Y: 0},
	utils.Point{X: 2, Y: 4}: {X: 0, Y: 1},
	utils.Point{X: 0, Y: 2}: {X: -1, Y: 0},
	utils.Point{X: 2, Y: 0}: {X: 0, Y: -1},
}

func (r Room) OrthogonalNeighbors(s RoomFindState) ([]utils.Point, []string) {
	name := r.recursive[s.point.Y][s.point.X]
	recursiveRoom := rooms[string(name)]
	fmt.Println("neighbors of", s.point, string(name))

	ret1 := []utils.Point{}
	ret2 := []string{}
	if ends, startFound := recursiveRoom.mundane.paths[s.from]; startFound {
		for _, p := range s.point.OrthogonalNeighbors(len(r.recursive), len(r.recursive[0]), true) {
			unit := utils.Point{X: s.point.X - p.X, Y: s.point.Y - p.Y}
			fmt.Println(s.point, "neighbor", string(name), p, unit, neighborToDir[unit])
			if _, endFound := ends[neighborToDir[unit]]; endFound {
				ret1 = append(ret1, p)
				ret2 = append(ret2, neighborToDir[unit])
			}
		}
	}
	return ret1, ret2
}

//func (r Room) Weight(from, to utils.Point) int {
//	diff := utils.Point{X: to.X - from.X, Y: to.Y - from.Y}
//	fromMap := r.mundane.paths[pointToEntry[diff]]
//	if toWeight, found := fromMap[pointToEntry[diff]]; found {
//		return toWeight
//	}
//	return math.MaxInt
//}

type Map struct {
	space, doors utils.Set[utils.Point]
	xMax, yMax   int
	paths        map[string]map[string]int
}

func (s *Map) OrthogonalNeighbors(p utils.Point) []utils.Point {
	return itx.FromSlice(p.OrthogonalNeighbors(s.xMax, s.yMax, true)).
		Filter(s.space.Contains).
		Collect()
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
	Weight(from, to utils.Point) int
}

type RoomFindState struct {
	point utils.Point
	from  string
}

var neighborToDir = map[utils.Point]string{
	utils.Point{X: 0, Y: 1}:  "S",
	utils.Point{X: 1, Y: 0}:  "E",
	utils.Point{X: 0, Y: -1}: "N",
	utils.Point{X: -1, Y: 0}: "W",
}

func (r *Room) findRecursivePath(start, dest utils.Point) []utils.Point {
	fScore := map[utils.Point]int{start: math.MaxInt}
	fScoreFn := func(s RoomFindState) int { return fScore[dest] + 1 }

	startNeighbors := r.StartNeighbors(start)
	startSet := itx.From(startNeighbors).
		Map(func(point utils.Point) RoomFindState {
			return RoomFindState{start, neighborToDir[point]}
		}).Collect()

	if len(startSet) == 0 {
		fmt.Println("no doors", start)
		return nil
	}

	openSet := pq.NewQueue[int, RoomFindState](fScoreFn, startSet...)

	cameFrom := map[utils.Point]utils.Point{}
	gScore := map[utils.Point]int{start: 0}

	for {
		if openSet.Len() == 0 {
			break
		}

		current := openSet.Peek()

		if current.point == dest {
			// Walk path
			fmt.Println("came from", cameFrom)
			path := walkPath(cameFrom, current.point)
			slices.Reverse(path)
			return append(path, current.point)
		} else {
			openSet.Poll()

			// For each neighbor of current
			//fmt.Println("getting neighbors", current)
			neighbors, dirs := r.OrthogonalNeighbors(current)
			fmt.Println("handling neighbors", current, neighbors, dirs)
			for nIdx, neighbor := range neighbors {
				dir := dirs[nIdx]
				g := gScore[current.point] + 1
				gState, found := gScore[neighbor]
				if !found || g < gState {
					cameFrom[neighbor] = current.point
					gScore[neighbor] = g
					fScore[neighbor] = g + 1
					openSet.Append(RoomFindState{neighbor, dir})
				}
			}
		}
	}
	fmt.Println("no path", start)
	return nil
}

func (r Room) StartNeighbors(start utils.Point) iter.Seq[utils.Point] {
	width := r.mundane.xMax
	return itx.FromSlice(
		start.OrthogonalNeighbors(r.mundane.xMax, r.mundane.yMax, false)).
		Filter(func(point utils.Point) bool {
			return point.X < 0 || point.Y < 0 || point.X >= width || point.Y >= width
		}).
		Map(func(point utils.Point) utils.Point {
			return utils.Point{X: point.X - start.X, Y: point.Y - start.Y}
		}).
		Seq()
}

func (r *Map) findPath(start, dest utils.Point) []utils.Point {
	fScore := map[utils.Point]int{start: math.MaxInt}
	fScoreFn := func(p utils.Point) int { return fScore[dest] + 1 }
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
	return nil
}

var mundaneToDir = map[utils.Point]string{
	utils.Point{X: 4, Y: 2}: "E",
	utils.Point{X: 2, Y: 4}: "S",
	utils.Point{X: 0, Y: 2}: "W",
	utils.Point{X: 2, Y: 0}: "N",
}

func (r *Map) findPaths() map[string]map[string]int {
	ret := make(map[string]map[string]int)
	for start := range r.doors {
		ret[mundaneToDir[start]] = map[string]int{}
	}

	for start := range r.doors {
		for dest := range r.doors {
			if _, found := ret[mundaneToDir[start]][mundaneToDir[dest]]; dest == start || found {
				continue
			}

			path := r.findPath(start, dest)
			if path != nil {
				ret[mundaneToDir[start]][mundaneToDir[dest]] = len(path)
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

//func (e Expansion) OrthogonalNeighbors(p utils.Point) []utils.Point {
//	fmt.Println("neighbors of", p)
//	room := e[p.Y][p.X]
//	return slices.Collect[utils.Point](itx.From2(maps.All(room.mundane.paths)).
//		Filter(func(point utils.Point, m map[utils.Point]int) bool {
//			return len(m) > 0
//		}).
//		Left().Seq(),
//	)
//}

var pointToEntry = map[utils.Point]utils.Point{
	utils.Point{X: 1, Y: 0}:  {X: 4, Y: 2},
	utils.Point{X: 0, Y: 1}:  {X: 2, Y: 4},
	utils.Point{X: -1, Y: 0}: {X: 0, Y: 2},
	utils.Point{X: 0, Y: -1}: {X: 2, Y: 0},
}

//func (e Expansion) Weight(from, to utils.Point) int {
//	fromRoom := e[from.Y][from.X]
//	diff := utils.Point{X: to.X - from.X, Y: to.Y - from.Y}
//	fromMap := fromRoom.mundane.paths[pointToEntry[diff]]
//	if toWeight, found := fromMap[pointToEntry[diff]]; found {
//		return toWeight
//	}
//	return math.MaxInt
//}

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

var rooms map[string]Room

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	rooms = parseInput(input)
	startRoom := rooms["T"]
	//disp := startRoom.recursive.expandRecursive(rooms)
	//for _, row := range disp.toGrid() {
	//	ctx.Println(row)
	//}
	//exp2 := disp.expandRecursive(rooms).toGrid()
	//for _, row := range exp2 {
	//	ctx.Println(len(row), row)
	//}
	//exp3 := exp2.expandRecursive(rooms).toGrid()
	//for _, row := range exp3 {
	//	ctx.Println(len(row), row)
	//}
	for _, line := range startRoom.recursive {
		ctx.Println(line)
	}

	for name, room := range rooms {
		for start, paths := range room.mundane.paths {
			ctx.Println(name, start, paths)
		}
	}

	recursiveStarts := utils.Set[utils.Point]{}
	recursiveEnds := utils.Set[utils.Point]{}
	starts := utils.Set[utils.Point]{}
	ends := utils.Set[utils.Point]{}
	for topY, topRow := range startRoom.recursive {
		for topX, topCell := range topRow {
			mundane := rooms[string(topCell)].mundane
			fmt.Println("mundane", mundane)
			for y := range mundane.yMax {
				for x := range mundane.xMax {
					topP := utils.Point{
						topX,
						topY,
					}
					p := utils.Point{x, y}
					if topX == 0 && x == 0 && mundane.doors.Contains(p) {
						recursiveStarts.Add(topP)
						starts.Add(p)
					} else if topX == mundane.xMax-1 && x == mundane.xMax-1 && mundane.doors.Contains(p) {
						recursiveEnds.Add(topP)
						ends.Add(p)
					}
				}
			}
		}
	}
	fmt.Println(recursiveStarts, recursiveEnds)
	ctx.Println(recursiveStarts, recursiveEnds)
	ctx.Println(startRoom.recursive)

	for y := range 5 {
		for x := range 5 {
			start := utils.Point{x, y}
			startNeighbors := startRoom.StartNeighbors(start)
			startSet := itx.From(startNeighbors).
				Map(func(point utils.Point) RoomFindState {
					return RoomFindState{start, neighborToDir[point]}
				}).Collect()
			fmt.Println("points", start, slices.Collect(startNeighbors), startSet)
			for _, neighborState := range startSet {
				points, dirs := startRoom.OrthogonalNeighbors(neighborState)
				fmt.Println(x, y, points, dirs)
			}
		}
	}

	for start := range recursiveStarts {
		for end := range recursiveEnds {
			fmt.Println("path", start, end, startRoom.findRecursivePath(start, end))
		}
	}

	fmt.Println(startRoom.OrthogonalNeighbors(RoomFindState{utils.Point{0, 2}, "W"}))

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
