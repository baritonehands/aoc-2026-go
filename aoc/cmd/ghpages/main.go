package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func copyAll(src, dst string) {
	// Copy the entire directory tree recursively
	err := os.CopyFS(dst, os.DirFS(src))
	if err != nil {
		panic(err)
	}
	fmt.Println("Directory copied successfully!")
}

const ghPagesRoot = "gh-pages/aoc-2026-go"

func main() {

	err := os.RemoveAll("gh-pages")
	if err != nil {
		panic(err)
	}

	aoc.InitApp()

	dayPages := itx.NaturalNumbers[int]().Drop(1).Take(12).Map(func(day int) string {
		return fmt.Sprintf("/day/%d/index.html", day)
	}).Collect()

	err = app.GenerateStaticWebsite(ghPagesRoot, &app.Handler{
		Name:        "Advent of Code 2026",
		Description: "Advent of Code 2026 Solutions",
		Resources:   app.GitHubPages("aoc-2026-go"),
		Styles:      []string{"/web/styles.css"},
		RawHeaders: []string{
			//"<base href=\"/aoc-2026-go/\"/>",
			"<link rel=\"stylesheet\" href=\"https://cdn.jsdelivr.net/npm/purecss@3.1.0/build/pure-min.css\" integrity=\"sha384-kj0X2NG2KHBie8Tq8fH1kxnyWM9XsXQpq7XdwbKmFKjwwaXGKBlB2Klu3VOltSFx\" crossorigin=\"anonymous\">",
		},
	}, dayPages...)

	copyAll("web", fmt.Sprintf("%v/web", ghPagesRoot))

	if err != nil {
		log.Fatal(err)
	}
}
