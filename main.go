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
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
