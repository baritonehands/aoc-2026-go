package main

import (
	"time"

	"github.com/baritonehands/aoc-2026-go/aoc"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func main() {
	aoc.InitApp()

	time.Sleep(250 * time.Millisecond)
	app.RunWhenOnBrowser()
}
