package solutions

type SolutionContext struct {
	Input string
}

type PartFn func(ctx *SolutionContext, input []string) int

type Solution struct {
	Source, Input                    string
	Part1, Part2                     PartFn
	AlternatesPart1, AlternatesPart2 []PartFn
}
