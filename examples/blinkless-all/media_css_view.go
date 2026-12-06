package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// This file draws the "CSS this player uses" card at the bottom of the audio
// and video tabs. It reads the same style string the player is painted with, so
// the list and the snippet cannot drift from what is on the screen.

//nolint:gochecknoglobals // compiled once, read-only
var mediaDecl = regexp.MustCompile(`[{;]\s*([a-z-]+)\s*:`)

const mediaCardCSS = `<style>` +
	`.mp-card{margin:12px 0 0 0;padding:12px 14px;border:1px solid #e2e8f0;border-radius:8px;background:#f8fafc}` +
	`.mp-title{font-size:13px;font-weight:bold;color:#0f172a}` +
	`.mp-sub{margin:2px 0 8px 0;font-size:11px;color:#475569}` +
	`.mp-props{display:flex;flex-wrap:wrap;margin:0 0 8px 0}` +
	`.mp-chip{margin:0 6px 6px 0;padding:2px 8px;border-radius:10px;background:#e0e7ff;color:#312e81;font-family:monospace;font-size:11px}` +
	`.mp-code{padding:8px 10px;border:1px solid #e2e8f0;border-radius:6px;background:#fff}` +
	`.mp-rule{margin:0 0 3px 0;font-family:monospace;font-size:11px;color:#334155}` +
	`.mp-sel{font-weight:bold;color:#9d174d}` +
	`</style>`

// mediaCSSProps lists the CSS properties a stylesheet declares, in the order
// they first appear, each once.
func mediaCSSProps(css string) []string {
	seen := map[string]bool{}

	var out []string

	for _, m := range mediaDecl.FindAllStringSubmatch(css, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}

	return out
}

// mediaCSSCard returns the card for one player: the property chips, then one
// line per rule of its stylesheet. css is the player's <style> element.
func mediaCSSCard(name, css string) string {
	body := strings.TrimSuffix(strings.TrimPrefix(css, "<style>"), "</style>")
	props := mediaCSSProps(body)

	var b strings.Builder

	b.WriteString(mediaCardCSS)
	fmt.Fprintf(&b, `<div class="mp-card"><div class="mp-title">CSS the %s uses</div>`, html.EscapeString(name))
	fmt.Fprintf(&b, `<div class="mp-sub">%d properties, every one an ordinary supported style. `+
		`There is no audio or video element: the page is plain boxes, and the page tick moves the progress fill.</div>`, len(props))
	b.WriteString(`<div class="mp-props">`)

	for _, p := range props {
		fmt.Fprintf(&b, `<div class="mp-chip">%s</div>`, html.EscapeString(p))
	}

	b.WriteString(`</div><div class="mp-code">`)

	for _, rule := range strings.Split(body, "}") {
		sel, decls, ok := strings.Cut(rule, "{")
		if !ok {
			continue
		}

		fmt.Fprintf(&b, `<div class="mp-rule"><span class="mp-sel">%s</span> { %s }</div>`,
			html.EscapeString(strings.TrimSpace(sel)), html.EscapeString(strings.ReplaceAll(strings.TrimSpace(decls), ";", "; ")))
	}

	b.WriteString(`</div></div>`)

	return b.String()
}
