# Audio and video players

ownframe has no `<audio>` or `<video>` element and no audio API. A page can still run
a real player: plain boxes for the controls and the bars, and Go code that plays the
sound and paints the picture. The **Audio player** and **Video player** tabs of
`ownframe-examples/blinkless-all` do exactly that, and this page records how they work and what
they run into. The player code is example-side (`ownframe-examples/music`, `ownframe-examples/video`);
package `ownframe` imports neither.

## What each tab plays

| Tab | Clip | Decoded by | Files |
|---|---|---|---|
| **Audio player** | "3 AM Echoes", btahir, Open Lo-Fi, **CC0**, 97 s, MP3, 1.1 MB | `ownframe-examples/music` (Ebiten MP3 decoder) | `tab_audio.go`, `audio_session.go`, `audio_tick.go`, `audio_seek.go` |
| **Video player** | Big Buck Bunny seconds 22 to 38, Blender Foundation, **CC BY 3.0**, 16 s, 320x180 at 24 fps, MPEG-1 video and MP2 audio, 1.5 MB | `ownframe-examples/video` over `github.com/gen2brain/mpeg` (pure Go, no cgo) | `tab_video.go`, `video_session.go`, `video_tick.go`, `ownframe-examples/video/` |

Attribution for both clips is shown on the tab. The video clip's source URL and the
`ffmpeg` command that made it are in `ownframe-examples/video/assets/ATTRIBUTION`.

## Audio context

`Run`, `BindMobile` and `Serve` create the 48 kHz Ebiten audio context ([window.md](window.md#audio)).
The blinkless-all window opens with `NoAudio`, so it starts on a machine with no sound
device. Each tab creates the context the first time Play is pressed. Ebiten opens the
device on the next frame, and on a machine with no device it ends the window. The Video
tab first checks that a device is likely present (a PulseAudio or PipeWire socket, the WSLg
`PulseServer`, or an ALSA card; Linux only) and plays silent with a message when none is.
The Audio tab has no such check.

`Page.SetAudio` and `SetAudioPlayback` are not part of this. They only store a clip for
the `-web` preview to serve at `GET /audio` ([web.md](web.md)).

## Moving a bar without leaving paint behind

Both progress bars change the `width` of the fill with a style patch on the track:

```go
_ = page.PatchElements(ctx, []ownframe.ElementPatch{{
	ID:    "au-seek", // the track
	Edits: []ownframe.ElementEdit{{ID: "au-fill", Attribute: "style", Value: "width:240px"}},
}})
```

A patch changes only that box, does not parse or lay out the page again, and marks the
old and the new area as changed, so a bar dragged backwards repaints what it leaves.
Resizing the fill's paint operation in place (`ownframe.Fill`) is cheaper but marks
nothing as changed, and the part the fill gave up stayed blue on screen. Patch only when
the whole-pixel width changes. Text (time, status, button label) goes through the same
call and must sit in a box of a fixed size, because a patch may not change an element's size.

## Showing video frames

The library cannot change the pixels of an image in place. Each frame is registered with
`Page.SetImage` under a new name, then one `PatchElements` call points the `<img>` at it:

```go
page.SetImage("vp-frame-42", pngBytes)
_ = page.PatchElements(ctx, []ownframe.ElementPatch{{
	ID:    "vp-screen", // a fixed-size block that holds the <img>
	Edits: []ownframe.ElementEdit{{ID: "vp-surface", Attribute: "src", Value: "vp-frame-42"}},
}})
page.SetImage("vp-frame-41", nil) // drop the one the page no longer uses
```

The patch names the container. Patching the `<img>` directly is refused ("not a block or
table box"), so the `<img>` goes in the edit's `ID`. A 320x180 frame costs about 0.45 ms
(0.3 ms to encode an uncompressed PNG, 0.1 ms to patch), and a test asserts that
`Probe().Stats()` shows no new redraw, parse or full layout while the clip plays.
`Probe().Generation()` counts only successful redraws, not patches.

## Picture and sound stay together

- The whole clip is decoded into memory when the tab first opens (about 35 MB of YCbCr and
  3 MB of PCM, 150 to 250 ms). That makes a seek exact, because `gen2brain/mpeg`'s own
  seek can mislabel a frame by one. It also means this suits short clips only.
- The sound clock leads. The picture waits until the voice actually moves, jumps to the
  sound clock when the gap grows past 80 ms, and falls back to the wall clock if the voice
  does not start within one second. The status line then says "Silent: the audio output did
  not start".
- Leaving the tab pauses the clip.

## Seeking and scrubbing

The pointer handlers are `Handlers.Press` (a click jumps to that point) and
`DragStart`, `DragMove` and `DragEnd` (a drag scrubs). The `x` they receive is in page
coordinates, so compare it with the track's `Box` from `page.Boxes()`.

- **Video:** a drag pauses the clip, shows the frame under the pointer, and resumes on release.
- **Audio:** a drag holds the voice and draws the bar and time from the pointer. The voice
  is seeked once, on release, and a clip that was playing goes on. Seeking a playing MP3
  voice on every move flushes its buffer, so the bar lags and the sound stutters.

`Page.AddHandlers` replaces a callback that is already set; it does not chain. A page that
needs the audio and the video handlers must install one combined set (`mediaHandlers` in
`audio_seek.go` does this). In `-web` mode only `Press` is wired, so a click seeks and a
drag does not.

## Tests

- `go test -run Audio ./blinkless-all` and `go test -run Video ./blinkless-all`
  play each tab against a fake voice and a fake audio context, so no sound card is needed.
  They read the painted fill width and the video surface from `Probe().Display()`.
- `go test ./video` covers the decoder (frame count, size, duration), the player
  clock, seek, and the no-device paths.
- Audible output is not tested. Check it by hand in a window on a machine with a sound device.

## Limits

No keyboard shortcuts. No `<audio>` or `<video>` element. The video clip lives in memory,
so long clips are out. `-web` mode plays host-machine sound and does not support dragging.
