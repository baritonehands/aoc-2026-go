package components

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type Code struct {
	app.Compo
}

func (s *Code) Render() app.UI {
	return app.Pre().ID("code").Class("pure-u-12-24").Text("Code")
}
