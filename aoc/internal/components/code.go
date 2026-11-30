package components

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Code struct {
	app.Compo
	Text, Input string
}

func (s *Code) OnNav(ctx app.Context) {
	ctx.Update()
}

func (s *Code) Render() app.UI {
	golang := app.Window().Get("Prism").Get("languages").Get("go")
	highlighted := fmt.Sprintf("<code class=\"language-go\">%v</code>",
		app.Window().Get("Prism").Call("highlight", s.Text, golang, "go"))

	preStyle := map[string]string{
		"display": "flex",
		"flex":    "3",
	}

	inputStyle := map[string]string{
		"display":        "flex",
		"flex":           "1",
		"flex-direction": "column",
	}

	return app.Div().ID("code").Class("pure-u-1-2 main").Body(
		app.Pre().Class("language-go").Styles(preStyle).Body(
			app.Raw(highlighted),
		),
		app.Div().Class("pure-form", "pure-form-stacked").Styles(inputStyle).Body(
			app.Label().For("input").Text("Input:"),
			app.Textarea().ID("input").Styles(inputStyle).Text(s.Input),
		),
	)
}
