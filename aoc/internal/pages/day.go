package pages

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/components"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

const DayUrl = "/day/([0-9]+)/index.html$"

var DayUrlPattern = regexp.MustCompile(DayUrl)

type Day struct {
	app.Compo
	Day     int
	loading bool
	console *components.Console
	code    *components.Code
}

func NewDay() *Day {
	return &Day{
		console: components.NewConsole(),
		code:    &components.Code{},
	}
}

func (d *Day) RunDayParts(ctx app.Context, solution solutions.Solution, input string) {
	solutionCtx := solutions.SolutionContext{}
	inputLines := strings.Split(input, "\n")

	d.loading = true
	ctx.Update()
	fmt.Println("Loading solution...")
	ctx.Async(func() {
		part1Output := fmt.Sprintf("part1: %d", solution.Part1(&solutionCtx, inputLines))
		part2Output := fmt.Sprintf("part2: %d", solution.Part2(&solutionCtx, inputLines))
		fmt.Println(part1Output)
		fmt.Println(part2Output)

		alternates1Output := make([]string, 0, len(solution.AlternatesPart1))
		for idx, alternate := range solution.AlternatesPart1 {
			alternateOutput := fmt.Sprintf("part1 alternate %d: %d", idx+1, alternate(&solutionCtx, inputLines))
			alternates1Output = append(alternates1Output, alternateOutput)
		}

		alternates2Output := make([]string, 0, len(solution.AlternatesPart2))
		for idx, alternate := range solution.AlternatesPart2 {
			alternateOutput := fmt.Sprintf("part2 alternate %d: %d", idx+1, alternate(&solutionCtx, inputLines))
			alternates2Output = append(alternates2Output, alternateOutput)
		}

		ctx.Dispatch(func(ctx app.Context) {
			d.loading = false
			ctx.NewActionWithValue("console-println", part1Output)
			ctx.NewActionWithValue("console-println", part2Output)
			for _, alternate := range alternates1Output {
				ctx.NewActionWithValue("console-println", alternate)
			}
			for _, alternate := range alternates2Output {
				ctx.NewActionWithValue("console-println", alternate)
			}

			ctx.Update()
			fmt.Println("Done Loading")
		})
	})
}

func (d *Day) IfSolution(fn func(solution solutions.Solution), orElse func()) {
	if solution, ok := DayPartFns[d.Day]; ok {
		fn(solution)
	} else {
		orElse()
	}
}

func (d *Day) OnNav(ctx app.Context) {
	path := ctx.Page().URL().Path
	matches := DayUrlPattern.FindStringSubmatch(path)
	if matches == nil || len(matches) < 2 {
		fmt.Fprintln(os.Stderr, "DayUrlPattern.FindStringSubmatch() returned no matches")
		return
	}

	day, _ := strconv.Atoi(matches[1])
	fmt.Printf("Day Nav: %d, Comp: %p\n", day, d)

	if d.Day != 0 && d.Day != day {
		d.console.Clear()
	}
	d.Day = day

	d.IfSolution(func(solution solutions.Solution) {
		d.code.Text = solution.Source
		d.code.Input = solution.Input
		d.RunDayParts(ctx, solution, solution.Input)
	}, func() {
		d.code.Text = "N/A"
		d.code.Input = ""
	})

}

func (d *Day) OnMount(ctx app.Context) {
	fmt.Printf("Day Mount: %p\n", d)
	ctx.Handle("code-run", func(ctx app.Context, action app.Action) {
		fmt.Printf("Day code-run: %d\n", d.Day)
		ctx.NewActionWithValue("console-println", fmt.Sprintf("\nRunning day: %d...", d.Day))
		d.IfSolution(func(solution solutions.Solution) {
			if input, ok := action.Value.(string); ok {
				d.RunDayParts(ctx, solution, input)
			}
		}, func() {})
	})
}

func (d *Day) Render() app.UI {
	fmt.Printf("Day Render: %p\n", d)
	return app.Div().ID("day").Class("pure-u-7-8 pure-g").Body(
		app.H1().Class("pure-u-1 header").Text(fmt.Sprintf("Dec %d", d.Day)),
		app.Div().Class("main").Body(d.console, d.code),
	)
}
