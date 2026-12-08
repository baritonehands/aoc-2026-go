package day8

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils/trampoline"
)

const startPrefix = "Password start: "
const lengthPrefix = "Password length: "

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	seed := input[0][6:]
	start, _ := strconv.Atoi(input[1][(len(startPrefix)):])
	length, _ := strconv.Atoi(input[2][(len(lengthPrefix)):])
	fmt.Println(seed, start, length)

	pos := 0
	password := seed
	for step := 1; len(password) < start+length; step++ {
		toCopy := []byte(password[pos : pos+step])

		slices.Reverse(toCopy)
		password += string(toCopy)

		pos += 1
	}

	ctx.Println(password[start-1 : start+length-1])
	return 0
})

const passwordLengthFactor = 100_000_000_000_000

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	seed := input[0][6:]
	start, _ := strconv.Atoi(input[1][(len(startPrefix)):])
	length, _ := strconv.Atoi(input[2][(len(lengthPrefix)):])
	fmt.Println(seed, start, length)

	start += passwordLengthFactor

	// Length of string after n steps
	lengthAfter := func(n int) int {
		return len(seed) + (n * (n + 1) / 2)
	}

	allNums := itx.NaturalNumbers[int]().Drop(1)

	// Stole this logic from another solution, recursively walk backwards to the correct character
	var letterAt func(i int) trampoline.Bounce[byte]
	letterAt = func(i int) trampoline.Bounce[byte] {
		if i < len(seed) {
			return trampoline.Done(seed[i])
		}
		n, _ := allNums.Find(func(v int) bool {
			return lengthAfter(v) > i
		})
		offset := i - lengthAfter(n-1)
		return trampoline.Call(func() trampoline.Bounce[byte] {
			return letterAt(2*n - 2 - offset)
		})
	}

	password := string(itx.NaturalNumbers[int]().
		Take(uint(length)).
		Map(func(v int) byte {
			return trampoline.Trampoline(letterAt(start - 1 + v))
		}).
		Collect())
	ctx.Println(password)

	return 0
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
