package components

import (
	"fmt"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Nav struct {
	app.Compo
}

func dayLink(day int) app.UI {
	return app.A().
		Class("pure-menu-link").
		Href(fmt.Sprintf("/aoc-2026-go/day/%d/index.html", day)).
		Text(fmt.Sprintf("Dec %d", day))
}

func (s *Nav) Render() app.UI {
	return app.Div().ID("nav").Class("pure-u-1-8").Body(
		NewMenu(itx.NaturalNumbers[int]().Drop(1).Take(12).Map(dayLink).Collect()...),
	)
}
