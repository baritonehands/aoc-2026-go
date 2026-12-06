# Variables
BINARY_NAME := gh-pages/aoc-2026-go/web/app.wasm

# Default target
all: build

# Build the application
dev:
	go run -tags build aoc/cmd/ghpages/main.go

wgo:
	GOARCH=wasm GOOS=js wgo -verbose -xdir gh-pages go build -o $(BINARY_NAME) -tags debug aoc/cmd/app/main_wasm.go :: \
	GOARCH=arm64 GOOS=darwin go run -tags build aoc/cmd/ghpages/main.go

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
	rm -rf gh-pages/
	go run -tags build aoc/cmd/ghpages/main.go
	GOARCH=wasm GOOS=js go build -o $(BINARY_NAME) -ldflags='-s -w' -trimpath aoc/cmd/app/main_wasm.go
