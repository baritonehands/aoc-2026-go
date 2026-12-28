package day7

import (
	_ "embed"
	"fmt"
	"math/cmplx"
	"slices"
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

type matrixRow struct {
	vals map[string]complex128
	sum  complex128
}

const epsilon = 1e-12

func part2(ctx *solutions.SolutionContext, input []string) int {
	solved, inst := part1Impl(ctx, input)

	matrix := make([]matrixRow, 0, len(inst))
	for _, loc := range solved {
		if loc.pos != nil {
			curRow := matrixRow{
				vals: map[string]complex128{
					loc.node: complex(1, 0),
				},
				sum: complex(float64(loc.pos.X), float64(loc.pos.Y)),
			}
			matrix = append(matrix, curRow)
		}
	}
	for _, loc := range inst {
		if loc.from != nil {
			// loc - from = X,Yi
			curRow := matrixRow{
				vals: map[string]complex128{
					loc.node:    complex(1, 0),
					(*loc.from): complex(-1, 0),
				},
				sum: complex(float64(loc.distance.X), float64(loc.distance.Y)),
			}
			matrix = append(matrix, curRow)
		} else if loc.between != nil {
			// loc = (a + b) / 2
			// 0 = 2 * loc - a - b
			curRow := matrixRow{vals: map[string]complex128{
				loc.node: complex(2, 0),
			}}
			for _, mvar := range loc.between {
				curRow.vals[mvar] = complex(-1, 0)
			}
			matrix = append(matrix, curRow)
		} else {
			fmt.Println("unhandled", loc)
		}
	}

	varSet := utils.Set[string]{}
	for _, m := range matrix {
		for k := range m.vals {
			varSet.Add(k)
		}
	}
	vars := slices.Sorted(varSet.Seq())
	pivotRows := make(map[string]matrixRow, len(vars))

	for _, v := range vars {
		// Find pivot row with largest magnitude |coeff|
		bestIdx := -1
		maxMag := 0.0
		for i, r := range matrix {
			mag := cmplx.Abs(r.vals[v])
			if mag > maxMag {
				maxMag = mag
				bestIdx = i
			}
		}
		if v == "X" {
			fmt.Println("x best", bestIdx, maxMag)
		}

		// Skip if variable has no non-zero pivot (free variable / singular)
		if bestIdx == -1 || maxMag < epsilon {
			continue
		}

		// Extract pivot row from active slice
		pivot := matrix[bestIdx]
		if _, found := pivot.vals["X"]; found {
			fmt.Println("x deleted", v, bestIdx, maxMag, pivot)
		}
		matrix = slices.Delete(matrix, bestIdx, bestIdx+1)
		pivotRows[v] = pivot

		// Normalize pivot row so pivot.vals[v] == 1 + 0i
		pivotVal := pivot.vals[v]
		for k, val := range pivot.vals {
			pivot.vals[k] = val / pivotVal
		}
		fmt.Println("normalized", pivot, pivotVal, pivot.sum/pivotVal)
		pivot.sum /= pivotVal

		// Eliminate variable `v` from all remaining rows
		for i := range matrix {
			factor := matrix[i].vals[v]
			if cmplx.Abs(factor) < epsilon {
				delete(matrix[i].vals, v)
				continue
			}

			for k, pVal := range pivot.vals {
				if k == v {
					continue
				}
				// We must also consider that matrix[i].vals[k] might not exist
				// if it wasn't already in the map.
				currentVal := matrix[i].vals[k]
				updated := currentVal - factor*pVal
				if cmplx.Abs(updated) < epsilon {
					delete(matrix[i].vals, k) // Keep map sparse
				} else {
					matrix[i].vals[k] = updated
				}
			}
			matrix[i].sum -= factor * pivot.sum
			if cmplx.Abs(matrix[i].sum) < epsilon {
				matrix[i].sum = 0
			}
			delete(matrix[i].vals, v)
		}
	}

	// Check for inconsistent system (0 = non-zero RHS in leftover rows)
	for _, r := range matrix {
		if cmplx.Abs(r.sum) > epsilon {
			panic(fmt.Errorf("inconsistent system: residual %v", r.sum))
		}

	}

	solution := make(map[string]complex128, len(vars))
	for _, v := range slices.Backward(vars) {
		pivot, ok := pivotRows[v]
		if !ok {
			solution[v] = 0 // Free variable defaults to 0+0i
			continue
		}

		sum := pivot.sum
		for k, val := range pivot.vals {
			if v == "X" {
				fmt.Println("x solution", k, v, pivot, sum, val, solution[k])
			}
			if k != v {
				sum -= val * solution[k]
			}
		}
		solution[v] = sum
	}

	ctx.Println("part2", solution["X"]*-2)

	return 0
}

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
