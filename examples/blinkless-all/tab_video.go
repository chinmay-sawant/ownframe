package main

import (
	"fmt"
	"html"
	"math"
)

// Ids and actions of the Video player tab.
const (
	videoTabID = "video"

	videoPlayAction = "video-play"
	videoStopAction = "video-stop"
	videoMuteAction = "video-mute"

	videoScreenID  = "vp-screen"
	videoSurfaceID = "vp-surface"
	videoPlayID    = "vp-play"
	videoMuteID    = "vp-mute"
	videoTimeID    = "vp-time"
	videoFrameID   = "vp-frame"
	videoSeekID    = "vp-seek"
	videoFillID    = "vp-fill"
	videoVolID     = "vp-vol"
	videoVolFillID = "vp-vol-fill"
	videoVolTextID = "vp-vol-text"
	videoStatusID  = "vp-status"

	// The picture is the 320x180 clip drawn at twice its size.
	videoScreenW = 640
	videoScreenH = 360
	videoVolW    = 90 // CSS px of the volume track
)

// videoTab is the "Video player" tab. It holds no CSS properties: it plays a
// bundled clip. Its Head is bound to the app's session by App.bindVideo; until
// then it draws the player as it is before anything is pressed.
func videoTab() Tab {
	return Tab{ID: videoTabID, Title: "Video player", Head: func() string { return videoHead(videoView{}) }}
}

const videoCSS = `<style>` +
	`.vp-card{margin:8px 0;padding:12px 14px;border:1px solid #e2e8f0;border-radius:8px;background:#fff}` +
	`.vp-title{font-size:16px;font-weight:bold;color:#0f172a}` +
	`.vp-credit{margin:2px 0 10px 0;font-size:11px;color:#475569}` +
	`.vp-screen{width:640px;height:360px;background:#000;border-radius:4px;overflow:hidden}` +
	`.vp-img{display:block;width:640px;height:360px}` +
	`.vp-track{width:640px;height:12px;margin:8px 0 0 0;background:#e2e8f0;border-radius:6px;overflow:hidden}` +
	`.vp-fill{height:12px;background:#0f766e;border-radius:6px}` +
	`.vp-row{display:flex;align-items:center;margin:8px 0 0 0}` +
	`.vp-btn{display:block;flex:0 0 auto;width:56px;margin:0 8px 0 0;padding:4px 0;border-radius:4px;background:#0f766e;color:#fff;font-size:12px;font-weight:bold;text-align:center}` +
	`.vp-stop{background:#be123c}` +
	`.vp-mute{background:#64748b}` +
	`.vp-time{flex:0 0 auto;width:136px;font-family:monospace;font-size:12px;color:#334155}` +
	`.vp-frame{flex:0 0 auto;width:104px;font-family:monospace;font-size:11px;color:#64748b}` +
	`.vp-vol{display:flex;align-items:center;margin:0 0 0 auto}` +
	`.vp-vol-lbl{margin:0 8px 0 0;font-size:11px;color:#475569}` +
	`.vp-vol-track{flex:0 0 auto;width:90px;height:10px;background:#e2e8f0;border-radius:5px;overflow:hidden}` +
	`.vp-vol-fill{height:10px;background:#0d9488;border-radius:5px}` +
	`.vp-vol-text{flex:0 0 auto;width:40px;margin:0 0 0 6px;font-family:monospace;font-size:11px;color:#334155}` +
	`.vp-status{width:640px;height:34px;overflow:hidden;margin:10px 0 0 0;padding:5px 8px;border:1px solid #99f6e4;border-radius:6px;background:#f0fdfa;font-size:12px;color:#134e4a}` +
	`.vp-note{margin:10px 0 0 0;font-size:11px;color:#64748b}` +
	`</style>`

// videoNote says what the player is and is not.
const videoNote = "The library has no video element. This player is example code: github.com/gen2brain/mpeg decodes the MPEG-1 picture and the MP2 sound in pure Go, " +
	"and each frame reaches the page as an image that the tick swaps with PatchElement, so the page is not laid out again. " +
	"The sound goes through the Ebiten audio context, and the picture follows the sound."

// videoView is what the player looks like at one moment. The tick keeps the
// page in step with it, and videoHead draws it whole.
type videoView struct {
	Title, Credit string
	PlayLabel     string
	MuteLabel     string
	TimeText      string
	FrameText     string
	Status        string
	VolText       string
	// Fraction of the clip played, Volume as the slider shows it, both 0 to 1.
	Fraction float64
	Volume   float64
	// Frame names the image the surface shows.
	Frame string
}

// videoFillPx is the width in CSS px of the played part of the seek bar.
func videoFillPx(frac float64) int {
	return int(math.Round(min(max(frac, 0), 1) * videoScreenW))
}

// videoVolPx is the width in CSS px of the volume fill.
func videoVolPx(vol float64) int {
	return int(math.Round(min(max(vol, 0), 1) * videoVolW))
}

// videoHead is the player drawn as v says.
func videoHead(v videoView) string {
	if v.PlayLabel == "" {
		v = videoIdleView()
	}

	return videoCSS + fmt.Sprintf(
		`<div class="vp-card">`+
			`<div class="vp-title">%s</div>`+
			`<div class="vp-credit">%s</div>`+
			`<div id="%s" class="vp-screen"><img id="%s" class="vp-img" src="%s" alt="%s"></div>`+
			`<div id="%s" class="vp-track"><div id="%s" class="vp-fill" style="width:%dpx"></div></div>`+
			`<div class="vp-row">`+
			`<div id="%s" class="vp-btn" data-action="%s">%s</div>`+
			`<div id="vp-stop" class="vp-btn vp-stop" data-action="%s">Stop</div>`+
			`<div id="%s" class="vp-time">%s</div>`+
			`<div id="%s" class="vp-frame">%s</div>`+
			`<div class="vp-vol">`+
			`<div id="%s" class="vp-btn vp-mute" data-action="%s">%s</div>`+
			`<div class="vp-vol-lbl">Volume</div>`+
			`<div id="%s" class="vp-vol-track"><div id="%s" class="vp-vol-fill" style="width:%dpx"></div></div>`+
			`<div id="%s" class="vp-vol-text">%s</div>`+
			`</div></div>`+
			`<div id="%s" class="vp-status">%s</div>`+
			`<div class="vp-note">%s</div>`+
			`</div>`,
		html.EscapeString(v.Title), html.EscapeString(v.Credit),
		videoScreenID, videoSurfaceID, v.Frame, html.EscapeString(v.Title+", video frame"),
		videoSeekID, videoFillID, videoFillPx(v.Fraction),
		videoPlayID, videoPlayAction, html.EscapeString(v.PlayLabel), videoStopAction,
		videoTimeID, html.EscapeString(v.TimeText),
		videoFrameID, html.EscapeString(v.FrameText),
		videoMuteID, videoMuteAction, html.EscapeString(v.MuteLabel),
		videoVolID, videoVolFillID, videoVolPx(v.Volume),
		videoVolTextID, html.EscapeString(v.VolText),
		videoStatusID, html.EscapeString(v.Status),
		html.EscapeString(videoNote),
	) + mediaCSSCard("video player", videoCSS)
}
