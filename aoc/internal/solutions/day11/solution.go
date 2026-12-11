package day11

import (
	"cmp"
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
	invert(output part2Interval) []part2Interval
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

func (a arithmetic) invert(output part2Interval) []part2Interval {
	switch a.op {
	case "+":
		return []part2Interval{output.invertedAdd(a.literal)}
	case "-":
		return []part2Interval{output.invertedSub(a.literal)}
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

func (c conditional) invert(output part2Interval) []part2Interval {
	inverted := c.whenTrue.invert(output)[0]
	//fmt.Println(inverted)

	ret := []part2Interval{}

	switch c.op {
	case ">":
		// For all in range that are <= literal, pass through
		//if lte, found := output.invertedLte(c.literal); found {
		//	ret = append(ret, lte)
		//}
		prevMinCond := output.min
		prevMaxCond := min(output.max, c.literal)
		if prevMinCond <= prevMaxCond {
			ret = append(ret, part2Interval{prevMinCond, prevMaxCond})
		}

		// For all in range where $ == whenTrue.invert(output),
		//if gte, found := inverted.invertedGte(c.literal); found {
		//	if gte.min == c.literal {
		//		gte.min = c.literal + 1
		//	}
		//	if gte.min <= gte.max {
		//		ret = append(ret, gte)
		//	}
		//}
		prevMin := inverted.min
		prevMax := inverted.max
		prevMinCond = max(prevMin, c.literal+1)
		prevMaxCond = prevMax
		if prevMinCond <= prevMaxCond {
			ret = append(ret, part2Interval{prevMinCond, prevMaxCond})
		}
		// Ex 4204 -> 4204 and values where input = 4204 invert
		break
	case "<":
		// For all in range that are >= literal, pass through
		//if gte, found := output.invertedGte(c.literal); found {
		//	ret = append(ret, gte)
		//}
		prevMinCond := max(output.min, c.literal)
		prevMaxCond := output.max
		if prevMinCond <= prevMaxCond {
			ret = append(ret, part2Interval{prevMinCond, prevMaxCond})
		}

		// For all in range where $ == whenTrue.invert(output),
		//if lte, found := inverted.invertedLte(c.literal); found {
		//	if lte.max == c.literal {
		//		lte.max = c.literal - 1
		//	}
		//	if lte.min <= lte.max {
		//		ret = append(ret, lte)
		//	}
		//}
		prevMin := inverted.min
		prevMax := inverted.max
		prevMinCond = prevMin
		prevMaxCond = min(prevMax, c.literal-1)
		if prevMinCond <= prevMaxCond {
			ret = append(ret, part2Interval{prevMinCond, prevMaxCond})
		}
		break
	}
	//return part2Interval{
	//	min: int64(math.Min(float64(output.min), float64(inverted.min))),
	//	max: int64(math.Max(float64(output.max), float64(inverted.max))),
	//}
	return ret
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

type part2Interval struct {
	min, max int64
}

func comparePart2Intervals(a, b part2Interval) int {
	return cmp.Or(cmp.Compare(a.min, b.min), cmp.Compare(a.max, b.max))
}

func (i part2Interval) invertedAdd(literal int64) part2Interval {
	return part2Interval{i.min - literal, i.max - literal}
}

func (i part2Interval) invertedSub(literal int64) part2Interval {
	return part2Interval{literal - i.min, literal - i.max}
}

func (i part2Interval) invertedLte(literal int64) (part2Interval, bool) {
	ret := i
	if ret.min > literal {
		return part2Interval{}, false
	}
	if ret.max > literal {
		ret.max = literal
	}
	return ret, true
}

func (i part2Interval) invertedGte(literal int64) (part2Interval, bool) {
	ret := i
	if ret.max < literal {
		return part2Interval{}, false
	}
	if ret.min < literal {
		ret.min = literal
	}
	return ret, true
}

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {

	instLog = nil

	output := []part2Interval{{min: 2026, max: 2026}}
	nextOutput := make([]part2Interval, 0, len(output))
	instrs := parseInput(input)
	slices.Reverse(instrs)

	condLimit := 100
	endInst := -1
	var inst instruction
	endBacktrack := false
	for endInst, inst = range instrs {

		for _, orig := range output {
			res := inst.invert(orig)
			nextOutput = append(nextOutput, res...)
			//fmt.Println(orig, "->", res)
		}
		if len(nextOutput) == 0 {
			fmt.Println("empty output!", endInst, inst, output)
			break
		}
		output = combineIntervals(nextOutput)
		nextOutput = nextOutput[:0]

		switch inst.(type) {
		case conditional:
			condLimit--
			if condLimit == 0 {
				fmt.Println("conditional break")
				endBacktrack = true
			}
			break
		case arithmetic:

			break
		}

		if endBacktrack {
			break
		}
	}

	fmt.Println(output)

	for i := range int64(10) {
		lteInterval := part2Interval{min: i, max: i + i}
		lte, found := lteInterval.invertedLte(5)
		fmt.Println("lte", lteInterval, 5, lte, found)

		gteInterval := part2Interval{min: i, max: i + i}
		gte, found := gteInterval.invertedGte(5)
		fmt.Println("gte", i, gteInterval, 5, gte, found)
	}

	//for _, interval := range output {
	//	for acc := interval.min; acc <= interval.max; acc++ {
	//		idx := len(input) - endInst - 1
	//		fmt.Println("starting from", input[idx:])
	//		result := part1Impl(ctx, input[idx:], acc)
	//		ctx.Println("p2 test", acc, "->", result)
	//	}
	//}
	fmt.Println(endInst)

	return 2026
})

func combineIntervals(output []part2Interval) []part2Interval {
	slices.SortFunc(output, comparePart2Intervals)
	//fmt.Println("after sorting", output)
	return it.Fold(slices.Values(output), func(agg []part2Interval, interval part2Interval) []part2Interval {
		if len(agg) == 0 {
			return append(agg, interval)
		}

		last := agg[len(agg)-1]
		if interval.min <= last.max+1 {
			last.max = max(last.max, interval.max)
			return agg
		}

		//fmt.Println("appending", last, interval)
		return append(agg, interval)
	}, []part2Interval{})
}

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
