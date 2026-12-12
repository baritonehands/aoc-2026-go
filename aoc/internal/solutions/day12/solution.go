package day12

import (
	_ "embed"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
)

type Sizer interface {
	Len() int
}

type Seqable[T fmt.Stringer] interface {
	Seq2() iter.Seq2[int, T]
}

type Indexer[T fmt.Stringer] interface {
	AtIndex(idx int) T
}

type GridLike[T fmt.Stringer] interface {
	Sizer
	Seqable[T]
	Indexer[T]
}

type Row string

func (r Row) String() string {
	return string(r)
}

type Grid[S fmt.Stringer] []S

func (g Grid[S]) AtIndex(idx int) S {
	return g[idx]
}

func (g Grid[S]) Len() int {
	return len(g)
}

func (g Grid[S]) Seq2() iter.Seq2[int, S] {
	return slices.All(g)
}

type Room[S fmt.Stringer] struct {
	recursive, mundane Grid[S]
}

func (r Room[S]) Len() int {
	return len(r.recursive)
}

func (r Room[S]) Seq2() iter.Seq2[int, S] {
	return slices.All(r.recursive)
}

func (r Room[S]) AtIndex(idx int) S {
	return r.recursive.AtIndex(idx)
}

func (g Grid[S]) expandRecursive[R GridLike[S]](allRooms map[string]Room[Row]) Expansion[S, R] {
	ret := make(Expansion[S, R], 0, len(g))
	for _, room := range g.Seq2() {
		retRow := make([]R, 0, len(room.String()))
		fmt.Println("Making row", room)
		for _, name := range room.String() {
			curMap := allRooms[string(name)]
			var val R = []S{}
			retRow = append(retRow, curMap.recursive...)
		}
		ret = append(ret, retRow)
	}
	return ret
}

type Expansion[S fmt.Stringer, T GridLike[S]] [][]T

//func (e Expansion[S, T]) toGrid() GridLike[S] {
//	ret := make(Grid[S], 0, len(e)*5)
//	for _, topRow := range e {
//		// topRow = 0-4
//		for row := range len(topRow) {
//			// row 0-4
//			var dispRow strings.Builder
//			for topCol := range topRow {
//				// topCol = 0-4
//				room := topRow[topCol]
//				if row > 4 {
//					fmt.Println(room, row, topCol, topRow)
//				}
//				dispRow.WriteString(room.AtIndex(row).String())
//			}
//			ret = append(ret, dispRow)
//		}
//	}
//	return ret
//}

func parseGrid(lines []string) Grid[Row] {
	grid := []Row{}
	for _, line := range lines {
		if line == "" {
			break
		}

		grid = append(grid, Row(line))
	}
	return grid
}

func parseRoom(lines []string) Room[Row] {
	recursive := parseGrid(lines)
	mundane := parseGrid(lines[len(recursive)+1:])
	return Room[Row]{recursive: recursive, mundane: mundane}
}

func parseInput(lines []string) map[string]Room[Row] {
	var name string
	ret := map[string]Room[Row]{}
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
	disp := startRoom.recursive.expandRecursive[Grid[Row]](rooms)
	for _, row := range disp {
		ctx.Println(row)
	}
	//for _, row := range disp.expandRecursive(rooms) {
	//	ctx.Println(len(row), row)
	//}
	fmt.Println("startRoom", startRoom)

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
