package components

import (
	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Menu struct {
	app.Compo
	children []app.UI
}

func NewMenu(children ...app.UI) *Menu {
	return &Menu{
		children: children,
	}
}

func (s *Menu) Render() app.UI {
	return app.Div().Class("pure-menu").Body(
		app.Ul().Class("pure-menu-list").Body(
			itx.FromSlice(s.children).Map(func(child app.UI) app.UI {
				return app.Li().Class("pure-menu-item").Body(child)
			}).Collect()...,
		),
	)
}
