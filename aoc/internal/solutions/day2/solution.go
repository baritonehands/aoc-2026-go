package day2

import (
	_ "embed"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

var pathSource = "roygbv"

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	path := pathSource

	var inst = input[0]
	pathPos := 0
	for instPos := 0; instPos < len(inst); instPos++ {
		nextPos := strings.Index(path, inst[instPos:instPos+1])
		if nextPos == 0 {
			nextPos = 6
		}
		pathPos += nextPos

		// Path is infinite, so just keep appending more if it's too short
		path = path[nextPos:]
		if len(path) < 6 {
			path += pathSource
		}
	}
	return pathPos
})

// Another solution, using infinite sequence
func part1Alternate(ctx *solutions.SolutionContext, input []string) int {
	// Infinite cycle of roygbv
	seq := utils.FlatMap(it.Repeat(pathSource), func(s string) iter.Seq[byte] {
		return itx.FromSlice([]byte(s)).Seq()
	})

	var inst = input[0]
	distance := 0
	instPos := 0
	curLen := 0
	for ch := range seq {
		if instPos >= len(inst) {
			break
		}

		if curLen > 0 && inst[instPos] == ch {
			distance += curLen
			curLen = 1
			instPos++
		} else {
			curLen++
		}
	}
	return distance
}

// Precomputing this seemed easiest
var bestColors = map[byte]string{
	'r': "rvbgyo",
	'v': "vbgyor",
	'b': "bgyorv",
	'g': "gyorvb",
	'y': "yorvbg",
	'o': "orvbgy",
}

func freqEmpty(freq map[byte]int64) bool {
	return it.All(itx.From(maps.Values(freq)).Map(func(i int64) bool {
		return i == 0
	}))
}

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	var inst = input[0]
	// Count of each character in input
	var freq = utils.Frequencies(slices.Values([]byte(inst)))
	fmt.Println(freq)

	cur := byte('r')
	distance := 0
	for {
		if freqEmpty(freq) {
			break
		}

		best := bestColors[cur]
		for distToAdd, ch := range best {
			if rem, ok := freq[byte(ch)]; ok && rem > 0 {
				// index of string is opposite of its distance
				distance += 6 - distToAdd
				// Mark character as used
				freq[byte(ch)]--
				// Next iteration
				cur = byte(ch)
				break
			}
		}
	}
	return distance
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2,
	AlternatesPart1: []solutions.PartFn{part1Alternate}}
