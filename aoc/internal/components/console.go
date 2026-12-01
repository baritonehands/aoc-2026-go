package components

import (
	"fmt"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/utils"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type Console struct {
	app.Compo
	buf *utils.RingBuffer[string]
}

func NewConsole() *Console {
	return &Console{
		buf: utils.NewRingBuffer[string](1024),
	}
}

func (c *Console) OnNav(ctx app.Context) {
	fmt.Printf("Console Nav: %p, %p\n", c, c.buf)
	c.println(fmt.Sprintf("Console Nav: %v", ctx.Page().URL().Path))
}

func (c *Console) OnMount(ctx app.Context) {
	fmt.Printf("Console Mount: %p, %p\n", c, c.buf)
	c.println(fmt.Sprintf("Console Mount: %v", ctx.Page().URL().Path))
	ctx.Handle("code-run", func(ctx app.Context, action app.Action) {
		ctx.Update()
	})
	ctx.Handle("console-println", func(ctx app.Context, action app.Action) {
		c.println(action.Value.(string))
		ctx.Update()
	})
}

func (c *Console) Render() app.UI {
	fmt.Printf("Console Render: %p, %p\n", c, c.buf)
	children := make([]app.UI, 0, c.buf.Len())
	itx.From(c.buf.All()).ForEach(func(v string) {
		children = append(children, app.Text(v))
	})
	return app.Div().ID("console").Class("pure-u-1-2 main").Body(
		app.Pre().Class("pure-u-1").Body(
			children...,
		),
	)
}

func (c *Console) Clear() {
	c.buf = utils.NewRingBuffer[string](1024)
	fmt.Printf("Console Clear: %p, %p\n", c, c.buf)
}

func (c *Console) println(output string) {
	c.buf.Push(output + "\n")
}
