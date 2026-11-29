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
		RawHeaders: []string{
			"<link rel=\"stylesheet\" href=\"https://cdn.jsdelivr.net/npm/purecss@3.1.0/build/pure-min.css\" integrity=\"sha384-kj0X2NG2KHBie8Tq8fH1kxnyWM9XsXQpq7XdwbKmFKjwwaXGKBlB2Klu3VOltSFx\" crossorigin=\"anonymous\">",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
