package aoc

import (
	"fmt"
	"net/url"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/components"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/pages"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Root struct {
	app.Compo
	nav *components.Nav
	day *pages.Day
}

func NewRoot() *Root {
	return &Root{
		nav: &components.Nav{},
		day: pages.NewDay(),
	}
}

func (r *Root) OnNav(ctx app.Context) {
	fmt.Printf("Root Nav: %p\n", r)
	if ctx.Page().URL().Path == "/aoc-2026-go/" {
		ctx.NavigateTo(&url.URL{Path: "/aoc-2026-go/day/1/index.html"})
	}
}

func (r *Root) OnMount(ctx app.Context) {
	fmt.Printf("Root Mount: %p\n", r)
}

func (r *Root) Render() app.UI {
	fmt.Printf("Root Render: %p\n", r)
	return app.Div().ID("layout").Class("content").Body(
		app.Div().ID("container").Class("pure-g").Body(
			r.nav,
			r.day,
		),
		app.Script().Src("/aoc-2026-go/web/prism_loader.js").Type("module").Defer(true),
	)
}

func InitApp() {
	app.Route("/", func() app.Composer { return NewRoot() })
	app.RouteWithRegexp(pages.DayUrl, func() app.Composer { return NewRoot() })
}
