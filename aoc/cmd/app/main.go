package main

import (
	"log"
	"net/http"

	"github.com/baritonehands/aoc-2026-go/aoc"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func main() {
	aoc.InitApp()

	log.Println("Starting server...")
	http.Handle("/", &app.Handler{
		Name:        "Advent of Code 2026",
		Description: "Advent of Code 2026 Solutions",
		Styles:      []string{"/web/styles.css"},
		RawHeaders: []string{
			"<link rel=\"stylesheet\" href=\"https://cdn.jsdelivr.net/npm/purecss@3.1.0/build/pure-min.css\" integrity=\"sha384-kj0X2NG2KHBie8Tq8fH1kxnyWM9XsXQpq7XdwbKmFKjwwaXGKBlB2Klu3VOltSFx\" crossorigin=\"anonymous\">",
		},
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
