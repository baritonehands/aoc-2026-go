package components

import "github.com/maxence-charriere/go-app/v11/pkg/app"

type Code struct {
	app.Compo
	Text string
}

func (s *Code) OnNav(ctx app.Context) {
	ctx.Update()
}

func (s *Code) Render() app.UI {
	return app.Pre().ID("code").Class("pure-u-1-2").Text(s.Text)
}
