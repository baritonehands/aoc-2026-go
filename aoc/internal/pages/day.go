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
	day     int
	nav     *components.Nav
	console *components.Console
	code    *components.Code
}

func NewDay() *Day {
	return &Day{
		nav:     &components.Nav{},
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
	d.day = day
	fmt.Println("Day:", day)
}

func (d *Day) Render() app.UI {
	return app.Div().ID("layout").Class("content").Body(
		app.Div().ID("container").Class("pure-g").Body(
			d.nav,
			d.console,
			d.code,
		),
	)
}
