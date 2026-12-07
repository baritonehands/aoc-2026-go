package main

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/BooleanCat/go-functional/v2/it/itx"
	"github.com/baritonehands/aoc-2026-go/aoc"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func CopyDirOverwrite(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Calculate the corresponding destination path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(dst, relPath)

		// Create directories (MkdirAll does nothing if the directory already exists)
		if d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			return os.MkdirAll(targetPath, info.Mode())
		}

		// Copy and overwrite files
		return copyFile(path, targetPath)
	})
}

func copyFile(srcFile, dstFile string) error {
	src, err := os.Open(srcFile)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}

	// os.O_TRUNC overwrites the file if it already exists
	dst, err := os.OpenFile(dstFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

const ghPagesRoot = "gh-pages/aoc-2026-go"

func main() {
	aoc.InitApp()

	dayPages := itx.NaturalNumbers[int]().Drop(1).Take(12).Map(func(day int) string {
		return fmt.Sprintf("/day/%d/index.html", day)
	}).Collect()

	err := app.GenerateStaticWebsite(ghPagesRoot, &app.Handler{
		Name:        "Advent of Code 2026",
		Description: "Advent of Code 2026 Solutions",
		Resources:   app.GitHubPages("aoc-2026-go"),
		Styles:      []string{"/web/styles.css"},
		RawHeaders: []string{
			"<link rel=\"stylesheet\" href=\"https://cdn.jsdelivr.net/npm/purecss@3.1.0/build/pure-min.css\" integrity=\"sha384-kj0X2NG2KHBie8Tq8fH1kxnyWM9XsXQpq7XdwbKmFKjwwaXGKBlB2Klu3VOltSFx\" crossorigin=\"anonymous\">",
			"<link rel=\"stylesheet\" href=\"https://cdn.jsdelivr.net/npm/prismjs@1.30.0/themes/prism.min.css\">",
			"<script src=\"https://cdn.jsdelivr.net/npm/prismjs@1.30.0/components/prism-core.min.js\" data-manual></script>",
			"<script src=\"https://cdn.jsdelivr.net/npm/prismjs@1.30.0/plugins/autoloader/prism-autoloader.min.js\"></script>",
			"<script src=\"/aoc-2026-go/web/prism_loader.js\" type=\"module\" defer></script>",
		},
	}, dayPages...)

	if err != nil {
		log.Fatal(err)
	}

	err = CopyDirOverwrite("web", fmt.Sprintf("%v/web", ghPagesRoot))

	if err != nil {
		log.Fatal(err)
	}
}
