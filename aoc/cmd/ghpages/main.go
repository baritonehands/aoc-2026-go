package main

import (
	"log"

	"github.com/baritonehands/aoc-2026-go/aoc"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func main() {
	aoc.InitApp()

	err := app.GenerateStaticWebsite("gh-pages/aoc-2026-go", &app.Handler{
		Name:        "Advent of Code 2026",
		Description: "Advent of Code 2026 Solutions",
		Resources:   app.GitHubPages("aoc-2026-go"),
	})

	if err != nil {
		log.Fatal(err)
	}
}
