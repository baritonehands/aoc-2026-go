package components

import (
	"container/ring"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Console struct {
	app.Compo
	buf *ring.Ring
}

func NewConsole() *Console {
	return &Console{
		buf: ring.New(1024),
	}
}

func (c *Console) Render() app.UI {
	return app.Pre().ID("console").Class("pure-u-9-24").Text("Console")
}
