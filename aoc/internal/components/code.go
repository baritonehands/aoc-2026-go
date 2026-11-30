package components

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Code struct {
	app.Compo
	Text string
}

func (s *Code) OnNav(ctx app.Context) {
	ctx.Update()
}

func (s *Code) Render() app.UI {
	golang := app.Window().Get("Prism").Get("languages").Get("go")
	highlighted := fmt.Sprintf("<code class=\"language-go\">%v</code>",
		app.Window().Get("Prism").Call("highlight", s.Text, golang, "go"))
	return app.Div().ID("code").Class("pure-u-1-2").Body(
		app.Pre().Class("language-go").Body(
			app.Raw(highlighted),
		),
	)
}
