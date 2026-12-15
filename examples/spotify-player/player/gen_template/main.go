// Command gen_template assembles the Spotify page fragments into the single
// template file compiled by ownframegen.
package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	shellHead = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Spotify — Player</title><style>`
	shellBody = `</style></head><body><div class="frame"><div class="page">`
	shellFoot = `</div></div></body></html>`
	filePerm  = 0o600
	dirPerm   = 0o755
)

func file(name string) string {
	b, err := os.ReadFile(filepath.Join("components", name)) //nolint:gosec // reason: fixed component names inside the example directory.
	if err != nil {
		log.Fatal(err)
	}

	return string(b)
}

func main() {
	styles := []string{
		"base.css", "sidebar.css", "topbar.css", "greeting.css",
		"shelf.css", "tracklist.css", "profile.css", "nowbar.css",
		"search.css", "library.css", "liked.css", "browse.css",
		"radio.css", "queue.css", "motion.css",
	}
	screens := []string{"search", "library", "liked", "browse", "radio", "queue"}

	var b strings.Builder
	b.WriteString(shellHead)
	for _, name := range styles {
		b.WriteString(file(name))
	}
	b.WriteString(shellBody)
	b.WriteString(file("sidebar.html"))
	b.WriteString(`<main class="main panel">`)
	b.WriteString(file("topbar.html"))
	b.WriteString(`{{if eq .Nav "home"}}`)
	b.WriteString(file("greeting.html"))
	b.WriteString(file("shelf.html"))
	b.WriteString(file("tracklist.html"))
	b.WriteString(`{{end}}`)
	b.WriteString(`{{if eq .Nav "profile"}}`)
	b.WriteString(file("profile.html"))
	b.WriteString(`{{end}}`)
	for _, name := range screens {
		b.WriteString(`{{if eq .Nav "` + name + `"}}`)
		b.WriteString(file(name + ".html"))
		b.WriteString(`{{end}}`)
	}
	b.WriteString(`</main>`)
	b.WriteString(file("nowbar.html"))
	b.WriteString(shellFoot)

	if err := os.MkdirAll("temp", dirPerm); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("temp", "spotify-view.html"), []byte(b.String()), filePerm); err != nil {
		log.Fatal(err)
	}
}
