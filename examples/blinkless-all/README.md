# blinkless-all

One window for every implemented CSS property in the catalog. Thirteen hand-built
tabs hold 150 properties: the ones that needed a custom example, mostly the
v0.1.14 draft properties. Generated
tabs hold the remaining implemented properties, grouped by area (layout and
box, borders and corners, text, animation and timelines, background and mask,
effects and transforms, SVG paint, `-webkit-` aliases, other), at most 20 rows
per tab. The total matches the implemented count in
`documentation/compatibility-matrix.md`.

Every row has a status badge, a note, a **Description** (the accepted values
from the matrix) and a **Validate** line (what to compare by eye and by
readout). A generated row shows a control box beside a box that sets the
property to a sample value, and a readout of both boxes' size and paint-operation
count. `props_gen.go` is generated from the matrix table; `props.go` builds the
tabs. A few properties (the mask position and size longhands) make the window
painter fall back to a bitmap, so their visible box leaves the declaration out
and the readout comes from the layout alone. The `font-variant*` family,
`font-feature-settings` and `text-autospace` replay natively. `writing-mode: vertical-rl` and `vertical-lr` replay natively as
quarter-turned glyphs; only other glyph rotations still fall back.

The top of the window states the catalog counts: how many properties the
catalog lists, how many are implemented, and how many of the properties on the hand-built
tabs are implemented, exported, partial or unsupported now. The numbers come from
`blinkless/testdata/css/catalog/properties.json`, so they move when a row is
flipped.

A family is a group of properties that one example covers. Two example boxes
can stand for eight properties, so the number on a tab is the number of
properties, not the number of boxes. Each row names the properties it also
covers.

| Tab | Properties |
|---|---|
| Navigation and UI | 20 |
| Draft borders and shapes | 18 |
| Motion path | 6 |
| Fragmentation and generated content | 7 |
| Reading order and misc | 5 |
| SVG leftovers | 5 |
| Scroll and scrollbars | 34 |
| SVG fill and stroke | 20 |
| Speech and aural | 19 |
| Block step | 5 |
| Line grid and line step | 4 |
| Draft sizing and values | 4 |
| MathML layout | 3 |
| Generated tabs (`all-*`) | the other implemented properties |

## Status badges

The badge on a row says what you can see, not only what the catalog says:

- **implemented**: the picture or behavior in the window shows the property, and a
  test checks it.
- **exported**: blinkless parses the property and exports it on `Box.Declared`, but
  nothing in the window acts on it. Only a few scroll properties stay here (see
  `exportedOnly` in `status.go`).
- **experimental learning**: the 16 properties of the rhythm and line grid, draft sizing
  and MathML tabs (`experimentalLearning` in `status.go`). Each row draws a picture of what
  the property does, from the exported values (`flex-line-count` from real engine layout),
  and the examples are still being worked out, so the rows are not counted as implemented
  or exported.
- **partial**: the engine lays the property out but the window painter does not draw it.

Two tabs show a property by drawing a picture from the exported values:

- **SVG fill and stroke** (`tab_svg_paint.go`, `svg_paint_demo.go`): blinkless paints
  `fill-color`, `fill-image`, `stroke-color`, `stroke-image`, `fill-break`, `stroke-break` (on SVG text with several lines, and on wrapped HTML text through a CSS gradient, a `url()` image or a plain color, with a gradient surviving `text-shadow`, an image sized, placed and tiled by `fill-size`, `fill-position`, `fill-repeat` and `fill-origin`, space-separated `rgb()` and `hsl()` colors, and the alpha of a fill color over a colored box: `html_text_fill_demo.go`), `stroke-align`,
  `stroke-alignment`, the dash adjust, justify and corner properties, and the fill and
  stroke repeat, size, position and origin longhands (tiles of a gradient paint). Each
  row shows a control picture next to the property picture, with a thin black line at
  the shape's true edge where the alignment matters.
- **Speech and aural** (`tab_speech.go`, `speech_plan.go`, `speech_view.go`,
  `speech_script.go`, `speech_mix.go`, `speech_backends.go`, `speech_session.go`): each
  row draws the speech plan from the engine's exported values (a timeline of pause, cue
  and rest bars around the spoken text, with meters for pitch, rate, volume, balance and
  stress) and every box has a **Play** button that says it aloud. No microphone or voice
  input is involved. The millisecond, hertz and percent values for keywords such as
  `strong` or `fast` are this demo's own choice, listed in each row's description,
  because CSS Speech leaves them to the implementation. See "Speech on your machine".

### Speech on your machine

The tab finds the voice of the machine it runs on and shows which one in a line above
each row. If none is found the line says what to install and the Play buttons stay grey.

| System | Speaks with | Plays with | To install |
| --- | --- | --- | --- |
| Linux | **espeak-ng** (or `espeak`) | `paplay`, `pw-play`, `aplay` or `ffplay` | `sudo apt install espeak-ng pulseaudio-utils` |
| Windows | **System.Speech (SAPI)** through PowerShell | WPF `MediaPlayer` (`Media.SoundPlayer` as the fallback) | nothing |
| macOS | **say** | `afplay` | nothing |
| WSL (no `espeak-ng`) | **Windows SAPI** through `powershell.exe` of the Windows side | Windows WPF `MediaPlayer` | nothing; sound comes out of Windows |
| Android | not wired: needs the `TextToSpeech` bridge in `examples/android-host` | | |

The engine only turns words into audio. The demo mixes the rest itself so it sounds the
same everywhere: pause and rest are silence (a tick marks the clip's start and end when
there is a gap), a cue is a tone, `voice-volume` is a gain, `voice-balance` pans the voice
between the two channels, `speak` and `speak-as` choose the words, and `voice-duration`
asks the engine again at the rate that fits. The engine applies `voice-rate`,
`voice-pitch`, `voice-stress` and `voice-family`; `voice-range` only has an effect on
macOS. While a clip plays, its box is outlined and a red playhead sweeps across it, on
the same time ruler as the bars (the playhead follows how long each step really sounds,
not the nominal length the plan draws). The row's status line says what is happening:
"Preparing the voice ...", "Playing: ... Voice: <the voice that spoke>. Saying: <the
words handed to the voice>", "Finished", "Cannot play: ..." or "Nothing to play: ...", so
a press never looks dead and `speak-as` and `voice-family` can be checked by reading the
words and the voice name. The voice-balance row has a **Check L/R** button that says
"Left" in the left speaker and "Right" in the right one, to tell a stereo machine from a
mono one before judging the balance. `voice-family` tries its entries in order: a quoted
name that is not installed falls through to the next entry (such as `female`), not to the
default voice. The Play button of a
skipped element (`speak: never`) is silent on purpose. In `-web` mode the sound plays on
the machine that runs the server. To speak through this machine's real voice without the
window, run `OWNFRAME_SPEECH_LIVE=1 go test -run TestSpeechLive -v ./examples/blinkless-all`.

### Audio player and Video player

Two tabs at the end hold no CSS properties. They show that a page can run a real media
player with no audio or video element.

The **Audio player** tab (`tab_audio.go`, `audio_session.go`, `audio_tick.go`) plays one
bundled clip, "3 AM Echoes" by btahir from the CC0 Open Lo-Fi collection (the file is
`assets/audio/3-am-echoes.mp3`, 1.1 MB, the same track `examples/spotify-player` ships; the
tab shows the title, creator, license and source). It decodes and plays through
`examples/music` on the Ebiten audio context. Play and Pause, Stop (rewinds), a volume
control in 10 percent steps, an elapsed and total time, a progress bar and a status line are
all there. Click the bar to jump, or drag it to scrub: a drag holds the voice and draws the
bar from the pointer, and the voice is moved once when you let go. While the clip plays the
page tick changes the progress fill's width with a style patch on the track (a whole pixel
at a time, so a bar dragged backwards repaints what it leaves) and rewrites the time and
status text with `PatchElement` when the text changes (at most once a second). The status line says what
is happening: "Decoding ...", "Playing ...", "Paused at ...", "Stopped.", "Finished." and
"No audio output on this machine (...). Nothing was played." when no audio context can be
made. If the player says it is playing but the position has not moved for two seconds, the
line says the audio device may not be open.

The window of this example is opened with `NoAudio`, so it starts silently on a machine with
no sound device (the Speech tab plays through the machine's own commands and needs no
context). The Audio player tab creates the 48 kHz context the first time Play is pressed.
Ebiten opens the device on the next frame, and a machine with no sound device ends the
window then. In `-web` mode `Serve` creates the context itself. `ownframe` has no audio API:
`Page.SetAudio` only stores a clip for the `-web` preview and plays nothing in a window.

The **Video player** tab (`tab_video.go`, `video_session.go`, `video_tick.go`, `examples/video`)
plays 16 s of Big Buck Bunny (Blender Foundation, CC BY 3.0; 320x180, 24 fps, MPEG-1 and MP2,
1.5 MB) decoded in pure Go by `gen2brain/mpeg`. It has Play and Pause, Stop, a seek bar you
click or drag, mute, a volume bar, the time and the frame count, with sound through the Ebiten
audio context. Each frame goes in with `SetImage` and one `PatchElements` call. It is
example-side only, with no `<video>` element. Both tabs end with a card that lists the CSS
properties the player uses, read from its own stylesheet. See
[documentation/media-players.md](../../documentation/media-players.md).

`go test -run Audio ./examples/blinkless-all` plays the tab against a fake voice and a fake
audio context, so it needs no sound card. It checks the painted fill width in the display
list: playing moves the bar, pause holds it, stop rewinds it, and a machine with no audio
context gets a clear status.

Each tab button loads a page that holds only that tab's section. The other
sections are not in the document, so nothing of them is laid out or painted.

Run it:

    go run ./examples/blinkless-all
    go run ./examples/blinkless-all -tab motion
    go run ./examples/blinkless-all -tab shapes -png shapes.png

`-png` lays the tab out and writes one picture without opening a window. Flags:
`-width`, `-height`, `-tab`, `-png`.

Test it:

    go test ./examples/blinkless-all

The engine stores each property and exports it as `Box.Declared` (or acts on it
in layout, for border clips, motion path, bookmarks and block-ellipsis). Where
the browser would act on a property, this program decides what happens in plain
functions (`nav_focus.go`, `read_order.go`, `motion_host.go`, `frag_host.go`)
that the tests call without a window. On the Navigation and UI tab the examples are live: arrow keys and on-screen buttons move focus, carets blink, fields take typing, sliders drag, the mock window drags and the image frames cycle (`nav_session.go`, `nav_draw.go`). `-tab nav -demo -demo-out DIR` plays a scripted session without a window and writes one PNG per step. A row stays `partial` in the catalog
until its behavior is checked by hand in the window.

Files: `app.go`, `catalog.go`, `page.go`, `tabs.go` and `main.go` are the shell. The page chrome (document, title bar, header counts, tab bar, section and rows) is written in `tmpl/*.html` and compiled by `cmd/ownframegen` into `page_gen.go`; after editing a template run `go generate ./examples/blinkless-all`.
Each tab has a `tab_<id>.go` and its own host and test files.

`-web ADDR` also has the live sessions (`web_live.go`): hover, click, key and
typed text from the web routes drive the same sessions the window uses. A click
carries the box under the point, not the point, so a slider click lands
mid-track, and dragging needs the window. `scripts/gui-drive.sh` in the
repository root of ownframe drives the real window; see
`documentation/testing.md`.
