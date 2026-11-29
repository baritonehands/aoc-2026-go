package components

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type Console struct {
	app.Compo
}

func (c *Console) Render() app.UI {
	return app.Div().ID("console").Class("pure-u-9-24").Text("Console")
}
