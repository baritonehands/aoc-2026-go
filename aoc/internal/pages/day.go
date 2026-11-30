package pages

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/components"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day1"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day10"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day11"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day12"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day2"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day3"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day4"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day5"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day6"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day7"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day8"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day9"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

const DayUrl = "/day/([0-9]+)/index.html$"

var DayUrlPattern = regexp.MustCompile(DayUrl)

var DayPartFns = map[int]solutions.Solution{
	1:  day1.Solution,
	2:  day2.Solution,
	3:  day3.Solution,
	4:  day4.Solution,
	5:  day5.Solution,
	6:  day6.Solution,
	7:  day7.Solution,
	8:  day8.Solution,
	9:  day9.Solution,
	10: day10.Solution,
	11: day11.Solution,
	12: day12.Solution,
}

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

	solutionCtx := solutions.SolutionContext{}
	if solution, ok := DayPartFns[day]; ok {
		inputLines := strings.Split(solution.Input, "\n")

		d.loading = true
		d.code.Text = solution.Source
		ctx.Update()
		fmt.Println("Loading solution...")
		ctx.Async(func() {
			part1Output := fmt.Sprintf("part1: %d", solution.Part1(&solutionCtx, inputLines))
			part2Output := fmt.Sprintf("part2: %d", solution.Part2(&solutionCtx, inputLines))
			fmt.Println(part1Output)
			fmt.Println(part2Output)

			ctx.Dispatch(func(ctx app.Context) {
				d.loading = false
				d.console.Println(part1Output)
				d.console.Println(part2Output)
				ctx.Update()
				fmt.Println("Done Loading")
			})
		})
	} else {
		d.code.Text = "N/A"
		d.console.Clear()
	}
}

func (d *Day) OnMount(ctx app.Context) {
	fmt.Printf("Day Mount: %p\n", d)
}

func (d *Day) Render() app.UI {
	fmt.Printf("Day Render: %p\n", d)
	return app.Div().ID("day").Class("pure-u-7-8 pure-g").Body(
		app.H1().Text(fmt.Sprintf("Dec %d", d.Day)),
		app.If(d.loading, func() app.UI {
			return app.Div().Text("Loading...")
		}).ElseSlice(func() []app.UI {
			return []app.UI{d.console, d.code}
		}),
	)
}
