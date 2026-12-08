package day8

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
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
		fmt.Println(string(toCopy), password)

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

	sum := 0
	n := 0
	for ; sum < passwordLengthFactor; n++ {
		sum += n
	}

	buffer := utils.NewRingBuffer[byte](n + 1000)
	buffer.PushAll(slices.Values([]byte(seed)))
	pos := 0
	bytesCopied := buffer.Len()
	thrownAway := 0
	for step := 1; buffer.Len() < buffer.Cap(); step++ {
		toCopy := buffer.PeekNBackward(step)
		buffer.PushAll(toCopy)
		bytesCopied += step
		buffer.DiscardN(step - pos) // Throw away
		thrownAway += step - pos

		pos += 1

		if step > 100_000 {
			break
		}
	}
	fmt.Println(pos, bytesCopied, thrownAway, buffer.Len())

	return n
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
