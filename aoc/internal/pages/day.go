package pages

import (
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/components"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

const DayUrl = "/day/([0-9]+)/index.html$"

var DayUrlPattern = regexp.MustCompile(DayUrl)

type Day struct {
	app.Compo
	Day     int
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

	if d.Day != day {
		d.Day = day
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
		d.console,
		d.code,
	)
}
