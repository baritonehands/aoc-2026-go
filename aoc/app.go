package aoc

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type App struct {
	app.Compo
}

func (s *App) Render() app.UI {
	return app.Div().Body(
		app.H1().Text("Hello WASM!"),
	)
}

func InitApp() {
	app.Route("/", func() app.Composer { return &App{} })
}
