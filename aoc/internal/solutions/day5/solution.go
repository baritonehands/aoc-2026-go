package day5

import (
	_ "embed"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/BooleanCat/go-functional/v2/it/op"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

type OperationFn func(state string) string
type Operation struct {
	value string
	fn    OperationFn
}

func (o Operation) String() string {
	return fmt.Sprintf("[%v]", o.value)
}

func oct(state string) string {
	octInt, _ := strconv.ParseInt(state, 10, 0)
	octStr := fmt.Sprintf("%o", octInt)
	return octStr
}

func bksp(state string) string {
	if len(state) > 1 {
		state = state[:len(state)-1]
	} else {
		state = "0"
	}
	return state
}

func arithmetic(operand int, operator string) OperationFn {
	return func(state string) string {
		n, _ := strconv.Atoi(state)
		var ret int
		if operator == "/" {
			ret = n / operand
		} else if operator == "*" {
			ret = n * operand
		}
		return strconv.Itoa(ret)
	}
}

func replace(from, to string) OperationFn {
	return func(state string) string {
		return strings.Replace(state, from, to, -1)
	}
}

func concat(input string) OperationFn {
	return func(state string) string {
		if state == "0" {
			return input
		}
		return state + input
	}
}

func parseInput(input string) []Operation {
	input = strings.NewReplacer("[", "", "]", "").Replace(input)
	ops := strings.Split(input, " ")
	ret := make([]Operation, 0, len(ops))
	for _, operator := range ops {
		var operation OperationFn
		if operator == "oct" {
			operation = oct
		} else if operator == "bksp" {
			operation = bksp
		} else if operator[0] == '/' {
			operand, _ := strconv.Atoi(operator[1:])
			operation = arithmetic(operand, "/")
		} else if operator[0] == '*' {
			operand, _ := strconv.Atoi(operator[1:])
			operation = arithmetic(operand, "*")
		} else if len(operator) > 1 && operator[1:3] == "->" {
			operation = replace(operator[0:1], operator[3:])
		} else {
			operation = concat(operator)
		}
		ret = append(ret, Operation{value: operator, fn: operation})
	}
	return ret
}

type Triple[T any] struct {
	T1, T2, T3 T
}

func allPermutations[T any](input []T) iter.Seq[Triple[T]] {
	return func(yield func(Triple[T]) bool) {
		for _, t1 := range input {
			for j := range input {
				t2 := input[j]

				for k := range input {
					t3 := input[k]

					if !yield(Triple[T]{t1, t2, t3}) {
						return
					}
				}
			}
		}
	}
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	ops := parseInput(input[0])
	ret := map[int]string{}

	for _, single := range ops {
		state := "0"
		state = single.fn(state)
		resultInt, _ := strconv.Atoi(state)
		fmt.Println("single", resultInt, single.String())
		if _, ok := ret[resultInt]; !ok {
			ret[resultInt] = single.String()
		}

		// Run again because my permutations utility doesn't include itself
		state = single.fn(state)
		resultInt, _ = strconv.Atoi(state)
		fmt.Println("double", resultInt, single.String()+single.String())
		if _, ok := ret[resultInt]; !ok {
			ret[resultInt] = single.String() + single.String()
		}

	}

	for double := range utils.Permutations(ops) {
		state := "0"
		state = double.P1.fn(state)
		state = double.P2.fn(state)
		resultInt, _ := strconv.Atoi(state)
		fmt.Println("double", resultInt, double.P1.String()+double.P2.String())
		if _, ok := ret[resultInt]; !ok {
			ret[resultInt] = double.P1.String() + double.P2.String()
		}
	}

	for triple := range allPermutations(ops) {
		state := "0"
		state = triple.T1.fn(state)
		state = triple.T2.fn(state)
		state = triple.T3.fn(state)
		resultInt, _ := strconv.Atoi(state)
		fmt.Println("triple", resultInt, triple.T1.String()+triple.T2.String()+triple.T3.String())
		if _, ok := ret[resultInt]; !ok {
			ret[resultInt] = triple.T1.String() + triple.T2.String() + triple.T3.String()
		}
	}

	sorted := slices.Collect(itx.From2(maps.All(ret)).Map(func(i int, s string) (utils.Pair[string], bool) {
		return utils.Pair[string]{strconv.Itoa(i), s}, true
	}).Left().Seq())
	slices.SortFunc(sorted, utils.PairCompare)

	return it.Fold(maps.Keys(ret), op.Add, 0)
})

func part2Recursive(ret map[int]string, curOps []Operation, curState string, allOps []Operation) {
	for _, single := range allOps {
		nextState := single.fn(curState)
		if nextState != curState && len(nextState) < 5 {
			resultInt, _ := strconv.Atoi(nextState)
			if _, ok := ret[resultInt]; !ok {
				ret[resultInt] = single.String()

				// Assume only unseen and < len 5 will recurse
				curOps = append(curOps, single)
				part2Recursive(ret, curOps, nextState, allOps)
				curOps = curOps[:len(curOps)-1]
			}
		}
	}
}

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	ops := parseInput(input[0])
	ret := map[int]string{}
	part2Recursive(ret, []Operation{}, "0", ops)
	return it.Fold(maps.Keys(ret), op.Add, 0)
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
