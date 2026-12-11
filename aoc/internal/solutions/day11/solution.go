package day11

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
)

type instruction interface {
	execute(acc int64) int64
	invert(acc int64) int64
}

type arithmetic struct {
	op      string
	literal int64
}

func (a arithmetic) execute(acc int64) int64 {
	switch a.op {
	case "+":
		return acc + a.literal
	case "-":
		return a.literal - acc
	default:
		panic("invalid operation")
	}
}

func (a arithmetic) invert(acc int64) int64 {
	switch a.op {
	case "+":
		return acc - a.literal
	case "-":
		return -acc + a.literal
	default:
		panic("invalid operation")
	}
}

type conditional struct {
	op       string
	literal  int64
	whenTrue instruction
}

func (c conditional) execute(acc int64) int64 {
	var result bool
	switch c.op {
	case ">":
		result = acc > c.literal
	case "<":
		result = acc < c.literal
	default:
		panic("invalid operation")
	}

	if result {
		return c.whenTrue.execute(acc)
	}
	return acc
}

func (c conditional) invert(acc int64) int64 {
	return 0
}

func parseLine(line string) instruction {
	parts := strings.Split(line, " ")

	op := parts[3]
	var literal int64
	if op == "+" {
		literal, _ = strconv.ParseInt(parts[4], 10, 64)
	} else {
		literal, _ = strconv.ParseInt(parts[2], 10, 64)
	}
	inst := arithmetic{op: parts[3], literal: literal}
	if len(parts) > 5 {
		consLiteral, _ := strconv.ParseInt(parts[8], 10, 64)
		cond := conditional{whenTrue: inst, op: parts[7], literal: consLiteral}
		return cond
	} else {
		return inst
	}
}

var instLog [][]string

func parseInput(input []string) []instruction {
	var instrs []instruction
	for _, line := range input {
		inst := parseLine(line)
		instrs = append(instrs, inst)
	}
	return instrs
}

func part1Impl(ctx *solutions.SolutionContext, input []string, initial int64) int64 {
	instrs := parseInput(input)

	ip := 0
	part1Answer := it.Fold(slices.Values(instrs), func(acc int64, inst instruction) int64 {
		result := inst.execute(acc)

		if instLog != nil {
			log := fmt.Sprintln(result, "=", acc, "->", inst)
			instLog[ip] = append(instLog[ip], log)
		}
		ip++

		return result
	}, initial)

	return part1Answer
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	ctx.Println("part1 (int64):", part1Impl(ctx, input, 2026))

	return 0
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	//results := []utils.Pair[int64]{}
	//for i := int64(1); i < math.MaxInt64 && i > 0; i <<= 1 {
	//	fmt.Println("Scheduling", i)
	//	ctx.Dispatch(func(otherCtx app.Context) {
	//		fmt.Println("Running", i-1)
	//		result := part1Impl(ctx, input, i-1)
	//		fmt.Println(result)
	//
	//		fmt.Println("Running", i)
	//		result = part1Impl(ctx, input, i)
	//		fmt.Println(result)
	//
	//		fmt.Println("Running", i+1)
	//		result = part1Impl(ctx, input, i+1)
	//		fmt.Println(result)
	//	})
	//
	//	//results = append(results, utils.Pair[int64]{i, result})
	//}

	for range input {
		instLog = append(instLog, []string{})
	}

	result := part1Impl(ctx, input, 16777215)
	ctx.Println("part2 (int64):", result)
	result = part1Impl(ctx, input, 16777216)
	ctx.Println("part2 (int64):", result)
	result = part1Impl(ctx, input, 33554431)
	ctx.Println("part2 (int64):", result)
	result = part1Impl(ctx, input, 8388607)
	ctx.Println("part2 (int64):", result)

	for _, log := range instLog {
		ctx.Println(log)
	}

	instLog = nil

	result = 2026
	instrs := parseInput(input)
	slices.Reverse(instrs)

	for _, inst := range instrs {
		switch val := inst.(type) {
		case conditional:
			fmt.Println("conditional break")
			return -1
		case arithmetic:
			orig := result
			result = val.invert(result)
			fmt.Println(orig, "->", result)
			break
		}
	}

	return 2026
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
