package aoc

import (
	"github.com/baritonehands/aoc-2026-go/aoc/internal/components"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type App struct {
	app.Compo
}

func (s *App) Render() app.UI {
	return app.Div().ID("layout").Class("content").Body(
		app.Div().ID("container").Class("pure-g").Body(
			&components.Nav{},
			&components.Console{},
			&components.Code{},
		),
	)
}

func InitApp() {
	app.Route("/", func() app.Composer { return &App{} })
}
