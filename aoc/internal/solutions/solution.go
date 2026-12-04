package solutions

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type SolutionContext struct {
	app.Context
}

func (sc *SolutionContext) Println(a ...any) {
	sc.NewActionWithValue("console-println", fmt.Sprintln(a...))
}

type PartFn func(ctx *SolutionContext, input []string) int

type Solution struct {
	Source, Input                    string
	Part1, Part2                     PartFn
	AlternatesPart1, AlternatesPart2 []PartFn
}
