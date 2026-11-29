# Variables
BINARY_NAME := web/app.wasm

# Default target
all: build

# Build the application
run:
	GOARCH=wasm GOOS=js go build -o $(BINARY_NAME) -tags debug aoc/cmd/app/main_wasm.go

	go run -tags debug aoc/cmd/app/main.go

wgo:
	GOARCH=wasm GOOS=js wgo -verbose -xdir gh-pages go build -o $(BINARY_NAME) -tags debug aoc/cmd/app/main_wasm.go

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
	GOARCH=wasm GOOS=js go build -o gh-pages/aoc-2026-go/$(BINARY_NAME) -ldflags='-s -w' aoc/cmd/app/main_wasm.go

	go run aoc/cmd/ghpages/main.go
