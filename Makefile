# Variables
BINARY_NAME := web/app.wasm

# Default target
all: build

# Build the application
build:
	GOARCH=wasm GOOS=js go build -o $(BINARY_NAME) -tags debug main_wasm.go

	go run -tags debug main.go

wgo:
	GOARCH=wasm GOOS=js wgo go build -o $(BINARY_NAME) -tags debug main_wasm.go

# Clean the binary
clean:
	go clean
	rm -f $(BINARY_NAME)
	rm gh-pages/aoc-2026-go/*

# Format code
fmt:
	go fmt ./...

serve:
	http-server gh-pages

release:
	GOARCH=wasm GOOS=js go build -o gh-pages/aoc-2026-go/$(BINARY_NAME) -ldflags='-s -w' main_wasm.go

	go run ghpages.go
