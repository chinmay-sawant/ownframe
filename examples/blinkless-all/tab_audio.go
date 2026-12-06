package main

import (
	"fmt"
	"html"
)

// Ids and actions of the Audio player tab.
const (
	audioTabID = "audio"

	audioPlayAction    = "audio-play"
	audioStopAction    = "audio-stop"
	audioVolDownAction = "audio-vol-down"
	audioVolUpAction   = "audio-vol-up"

	audioPlayID   = "au-play"
	audioFillID   = "au-fill"
	audioTimeID   = "au-time"
	audioStatusID = "au-status"
	audioVolFill  = "au-vol-fill"
	audioVolText  = "au-vol-text"

	audioBarW    = 480 // CSS px of the progress track
	audioVolBarW = 90  // CSS px of the volume track
	audioMinFill = 2   // the progress fill is never narrower, so it always has a box to find
)

// audioFillColor is the progress fill (#4f46e5) as the display list stores it.
//
//nolint:gochecknoglobals // read-only colour, as the stylesheet writes it
var audioFillColor = [3]float64{79.0 / 255, 70.0 / 255, 229.0 / 255}

// audioTab is the "Audio player" tab. It holds no CSS properties: it shows a
// working player. Its Head is bound to the app's session by App.bindAudio; until
// then it draws the player as it is before anything is pressed.
func audioTab() Tab {
	return Tab{ID: audioTabID, Title: "Audio player", Head: func() string { return audioHead(audioState{Volume: 1}) }}
}

const audioCSS = `<style>` +
	`.au-card{margin:8px 0;padding:12px 14px;border:1px solid #e2e8f0;border-radius:8px;background:#fff}` +
	`.au-title{font-size:16px;font-weight:bold;color:#1e1b4b}` +
	`.au-credit{margin:2px 0 10px 0;font-size:11px;color:#475569}` +
	`.au-row{display:flex;align-items:center;margin:0 0 8px 0}` +
	`.au-btn{display:block;flex:0 0 auto;margin:0 8px 0 0;padding:4px 12px;border-radius:4px;background:#4f46e5;color:#fff;font-size:12px;font-weight:bold}` +
	`.au-main{width:52px;text-align:center}` +
	`.au-stop{background:#be123c;width:52px;text-align:center}` +
	`.au-time{flex:0 0 auto;width:92px;font-family:monospace;font-size:12px;color:#334155}` +
	`.au-vol{display:flex;align-items:center;margin:0 0 0 auto}` +
	`.au-vol-lbl{margin:0 8px 0 0;font-size:11px;color:#475569}` +
	`.au-vol-btn{margin:0 6px;padding:4px 9px;background:#64748b}` +
	`.au-vol-track{flex:0 0 auto;height:6px;background:#e2e8f0;border-radius:3px;overflow:hidden}` +
	`.au-vol-fill{height:6px;background:#0d9488;border-radius:3px}` +
	`.au-vol-text{flex:0 0 auto;width:36px;margin:0 0 0 6px;font-family:monospace;font-size:11px;color:#334155}` +
	`.au-track{width:480px;height:8px;background:#e2e8f0;border-radius:4px;overflow:hidden}` +
	`.au-fill{height:8px;background:#4f46e5;border-radius:4px}` +
	`.au-status{height:32px;overflow:hidden;margin:10px 0 0 0;padding:5px 8px;border:1px solid #c7d2fe;border-radius:6px;background:#eef2ff;font-size:12px;color:#312e81}` +
	`.au-note{margin:10px 0 0 0;font-size:11px;color:#64748b}` +
	`</style>`

// audioFillPx is the width of the progress fill, in CSS px, for a fraction.
func audioFillPx(frac float64) float64 {
	return max(frac*audioBarW, audioMinFill)
}

// audioHead is the player drawn as st says. The tick keeps it in step after
// that, without laying the page out again.
func audioHead(st audioState) string {
	return audioCSS + fmt.Sprintf(
		`<div class="au-card">`+
			`<div class="au-title">%s</div>`+
			`<div class="au-credit">by %s. License: <b>%s</b>. Source: %s</div>`+
			`<div class="au-row">`+
			`<div id="%s" class="au-btn au-main" data-action="%s">%s</div>`+
			`<div id="au-stop" class="au-btn au-stop" data-action="%s">Stop</div>`+
			`<div id="%s" class="au-time">%s</div>`+
			`<div class="au-vol"><div class="au-vol-lbl">Volume</div>`+
			`<div id="au-vol-down" class="au-btn au-vol-btn" data-action="%s">-</div>`+
			`<div class="au-vol-track" style="width:%dpx"><div id="%s" class="au-vol-fill" style="width:%.0fpx"></div></div>`+
			`<div id="au-vol-up" class="au-btn au-vol-btn" data-action="%s">+</div>`+
			`<div id="%s" class="au-vol-text">%s</div></div>`+
			`</div>`+
			`<div id="%s" class="au-track"><div id="%s" class="au-fill" style="width:%.1fpx"></div></div>`+
			`<div id="%s" class="au-status">%s</div>`+
			`<div class="au-note">The clip is bundled with this example and decoded in Go. It plays through examples/music on the Ebiten audio context, `+
			`not through an audio element: ownframe has no audio element and no audio API. The bar and the time follow the sound with the page tick, `+
			`one fill moved in place, with no layout. Click or drag the bar to seek.</div>`+
			`</div>`,
		html.EscapeString(audioClipTitle), html.EscapeString(audioClipCreator), html.EscapeString(audioClipLicense), html.EscapeString(audioClipURL),
		audioPlayID, audioPlayAction, audioPlayLabel(st),
		audioStopAction,
		audioTimeID, audioTimeText(st),
		audioVolDownAction,
		audioVolBarW, audioVolFill, st.Volume*audioVolBarW,
		audioVolUpAction,
		audioVolText, audioVolumeText(st),
		audioSeekID, audioFillID, audioFillPx(st.Fraction()),
		audioStatusID, html.EscapeString(audioMessage(st))) + mediaCSSCard("audio player", audioCSS)
}
