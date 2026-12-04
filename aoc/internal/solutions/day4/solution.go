package day4

import (
	_ "embed"
	"slices"
	"strings"

	"github.com/BooleanCat/go-functional/v2/it"
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
)

func allQuestions(s string) bool {
	return it.All(itx.FromSlice([]byte(s)).Map(func(b byte) bool {
		return b == '?'
	}).Seq())
}

func charsEqual(bytes []byte) bool {
	freqs := utils.Frequencies(slices.Values(bytes))
	if len(freqs) == 1 {
		// All the same character
		return true
	} else if _, ok := freqs['?']; ok && len(freqs) == 2 {
		// All the same character or ?
		return true
	}
	return false
}

func allCharsEqual(words [][]byte) bool {
	wordLen := len(words[0])
	// Grab the nth byte from each chunk, and check if they're all equal or ?
	for i := range wordLen {
		bytes := make([]byte, 0, len(words))
		for _, word := range words {
			if i >= len(word) {
				// Last word can be shorter, fill in ?
				bytes = append(bytes, '?')
			} else {
				bytes = append(bytes, word[i])
			}
		}

		if !charsEqual(bytes) {
			return false
		}
	}
	return true
}

var part1 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	count := 0
	for _, line := range input {
		if allQuestions(line) {
			count++
			continue
		}

		i := 1
		for ; i < len(line); i++ {
			// Chunk line into size i pieces, if they're all equal then it's the best solution
			chunks := slices.Collect(slices.Chunk([]byte(line), i))
			if allCharsEqual(chunks) {
				count += i
				break
			}
		}
		if i == len(line) {
			// No shorter sequence
			count += len(line)
		}
	}
	return count
})

var part2 = solutions.PartFn(func(ctx *solutions.SolutionContext, input []string) int {
	fullBarcode := strings.Join(input, "")
	// Same thing as part1, but no line breaks
	return part1(ctx, []string{fullBarcode})
})

//go:embed input.txt
var input string

//go:embed solution.go
var source string

var Solution = solutions.Solution{Source: source, Input: input, Part1: part1, Part2: part2}
