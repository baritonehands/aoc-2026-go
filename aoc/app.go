package aoc

import (
	"net/url"

	"github.com/baritonehands/aoc-2026-go/aoc/internal/pages"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Root struct {
	app.Compo
}

func (r Root) OnNav(ctx app.Context) {
	ctx.NavigateTo(&url.URL{Path: "/aoc-2026-go/day/1/index.html"})
}

func InitApp() {
	app.Route("/", func() app.Composer { return &Root{} })
	app.RouteWithRegexp(pages.DayUrl, func() app.Composer {
		return pages.NewDay()
	})
}
