package day7

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils/trampoline"
)

type location struct {
	node     string
	pos      *utils.Point
	between  *[2]string
	distance *utils.Point
	from     *string
	derived  func() trampoline.Bounce[utils.Point]
}

func parseLine(line string) location {
	parts := strings.Split(line, " ")
	node := parts[0]
	ret := location{node: node}
	if parts[2] == "at" {
		pointParts := strings.Split(parts[3], ",")
		x, _ := strconv.Atoi(pointParts[0])
		y, _ := strconv.Atoi(pointParts[1])
		ret.pos = &utils.Point{x, y}
	} else if parts[2] == "between" {
		ret.between = &[2]string{parts[3], parts[5]}
	} else {
		pointParts := strings.Split(parts[2], ",")
		x, _ := strconv.Atoi(pointParts[0])
		y, _ := strconv.Atoi(pointParts[1])
		fromNode := parts[4]
		ret.from = &fromNode
		ret.distance = &utils.Point{x, y}
	}
	return ret
}

func part1Impl(ctx *solutions.SolutionContext, input []string) (map[string]location, []location) {
	inst := []location{}
	for _, line := range input {
		inst = append(inst, parseLine(line))
	}

	nextInst := []location{}
	solved := map[string]location{}
	for _, loc := range inst {
		if loc.pos != nil {
			solved[loc.node] = loc
		} else {
			nextInst = append(nextInst, loc)
		}
	}
	inst = nextInst
	nextInst = []location{}

	changed := true
	for {
		if len(inst) == 0 || !changed {
			break
		}

		changed = false
		for _, loc := range inst {

			if loc.distance != nil {
				if fromLoc, ok := solved[*loc.from]; ok {
					loc.pos = &utils.Point{fromLoc.pos.X + loc.distance.X, fromLoc.pos.Y + loc.distance.Y}
					if _, found := solved[loc.node]; found {
						fmt.Println("duplicate from")
					}
					solved[loc.node] = loc
					changed = true
				} else {
					nextInst = append(nextInst, loc)
				}
			} else if loc.between != nil {
				a, aOk := solved[loc.between[0]]
				b, bOk := solved[loc.between[1]]
				if aOk && bOk {
					locX := (b.pos.X + a.pos.X) / 2
					locY := (b.pos.Y + a.pos.Y) / 2
					loc.pos = &utils.Point{int(locX), int(locY)}
					if _, found := solved[loc.node]; found {
						fmt.Println("duplicate between")
					}
					solved[loc.node] = loc
					changed = true
				} else {
					nextInst = append(nextInst, loc)
				}
			}
		}
		inst = nextInst
		nextInst = []location{}
	}

	return solved, inst
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	solved, _ := part1Impl(ctx, input)

	shovel := solved["SHOVEL"]
	ctx.Println(*shovel.pos)
	return 0
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	solved, inst := part1Impl(ctx, input)

	hasRoot := utils.Set[string]{}
	for _, loc := range inst {
		hasRoot.Add(loc.node)
	}

	for i := range inst {
		loc := &inst[i]

		if loc.distance != nil {
			if fromLoc, ok := solved[*loc.from]; ok {
				loc.derived = func() trampoline.Bounce[utils.Point] {
					var fromPos utils.Point
					if fromLoc.pos != nil {
						fromPos = *fromLoc.pos
						return trampoline.Done(utils.Point{fromPos.X + loc.distance.X, fromPos.Y + loc.distance.Y})
					} else {
						return trampoline.Call(func() trampoline.Bounce[utils.Point] {
							fmt.Println("from")
							fromPos = trampoline.Trampoline(fromLoc.derived())
							return trampoline.Done(utils.Point{fromPos.X + loc.distance.X, fromPos.Y + loc.distance.Y})
						})
					}
				}
			}
			solved[loc.node] = *loc
		} else if loc.between != nil {

			var betweenToPoint = func(aPos, bPos utils.Point) utils.Point {
				locX := (aPos.X + bPos.X) / 2
				locY := (aPos.Y + bPos.Y) / 2
				return utils.Point{int(locX), int(locY)}
			}

			var reverseBetweenToPoint = func(aPos, bPos utils.Point) utils.Point {
				locX := aPos.X*2 - bPos.X
				locY := aPos.Y*2 - bPos.Y
				return utils.Point{int(locX), int(locY)}
			}

			// Handle X and other orphan items
			orphans := []string{}
			if !hasRoot.Contains(loc.between[0]) {
				orphans = append(orphans, loc.between[0])
			}
			if !hasRoot.Contains(loc.between[1]) {
				orphans = append(orphans, loc.between[1])
			}

			for _, orphan := range orphans {
				origLoc := loc
				fmt.Println("between X start", loc, solved[orphan])
				nodeX := location{node: "X"}
				nodeX.derived = func() trampoline.Bounce[utils.Point] {
					a := origLoc
					b := solved[orphan]
					// SCPTNS is between X and HSGQ
					//
					// Simplify
					// A.x = (X.x + B.x) / 2
					// A.x * 2 - B.x = X.x

					if a.pos != nil && b.pos != nil {
						aPos := *a.pos
						bPos := *b.pos
						return trampoline.Done(reverseBetweenToPoint(aPos, bPos))
					} else if a.pos != nil {
						aPos := *a.pos
						return trampoline.Call(func() trampoline.Bounce[utils.Point] {
							fmt.Println("x between w/a")
							bPos := trampoline.Trampoline(b.derived())
							return trampoline.Done(reverseBetweenToPoint(aPos, bPos))
						})
					} else if b.pos != nil {
						bPos := *b.pos
						return trampoline.Call(func() trampoline.Bounce[utils.Point] {
							fmt.Println("x between w/b")
							aPos := trampoline.Trampoline(a.derived())
							return trampoline.Done(reverseBetweenToPoint(aPos, bPos))
						})
					} else {
						return trampoline.Call(func() trampoline.Bounce[utils.Point] {
							fmt.Println("x between w/neither", a.node, b.node)
							aPos := trampoline.Trampoline(a.derived())
							bPos := trampoline.Trampoline(b.derived())
							return trampoline.Done(reverseBetweenToPoint(aPos, bPos))
						})
					}

				}
				fmt.Println("between X end", nodeX)
				solved[orphan] = nodeX
			}

			loc.derived = func() trampoline.Bounce[utils.Point] {
				a := solved[loc.between[0]]
				b := solved[loc.between[1]]
				if a.pos != nil && b.pos != nil {
					aPos := *a.pos
					bPos := *b.pos
					return trampoline.Done(betweenToPoint(aPos, bPos))
				} else if a.pos != nil {
					aPos := *a.pos
					return trampoline.Call(func() trampoline.Bounce[utils.Point] {
						fmt.Println("between w/a")
						bPos := trampoline.Trampoline(b.derived())
						return trampoline.Done(betweenToPoint(aPos, bPos))
					})
				} else if b.pos != nil {
					bPos := *b.pos
					return trampoline.Call(func() trampoline.Bounce[utils.Point] {
						fmt.Println("between w/b", a.node, b.node)
						aPos := trampoline.Trampoline(a.derived())
						return trampoline.Done(betweenToPoint(aPos, bPos))
					})
				} else {
					return trampoline.Call(func() trampoline.Bounce[utils.Point] {
						fmt.Println("between w/neither", a.node, b.node)
						aPos := trampoline.Trampoline(a.derived())
						bPos := trampoline.Trampoline(b.derived())
						return trampoline.Done(betweenToPoint(aPos, bPos))
					})
				}
			}
			solved[loc.node] = *loc
		} else {
			fmt.Println("underived", loc.node)
		}
	}

	x, ok := solved["X"]
	fmt.Println(x, ok)
	fmt.Println(trampoline.Trampoline(x.derived()), ok)

	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
