# ownframe

ownframe lets you build desktop and mobile GUIs with HTML and CSS without paying the memory, binary size, and security penalties of Chromium, WebKit, or JavaScript engines.

Formerly known as **go-gpui**.

<p align="left">
  <img src="assets/brand/gopher.webp" alt="ownframe Gopher mascot" width="140" />
</p>

Write screens in HTML and CSS, and application logic in Go. ownframe lays out screens with [blinkless](https://github.com/chinmay-sawant/blinkless), rasterizes with [skialess](https://github.com/chinmay-sawant/skialess), and opens a window with Ebiten. It ships no Chromium, WebKit, WebView, or JavaScript runtime.

Target native hosts (currently in the `v0.0.x` preview cycle; no `v1.0` tag yet) are desktop (Linux, Windows, macOS) and Android, for an operator you control. Native means one compiled Go process and an Ebiten window or Activity. On Linux, the experimental AT-SPI bridge makes the window visible to Accerciser and Orca. On Windows (`amd64` and `arm64`), the preview UI Automation provider answers NVDA and Narrator. On Android, `AccessibilityBridge` exposes a virtual node tree to TalkBack. VoiceOver cannot inspect the window because the macOS VoiceOver (`NSAccessibility`) adapter is not shipped yet (see [native accessibility status](documentation/accessibility-native.md)).

The Pages workflow builds the [website and its nine WebAssembly demos](https://chinmay-sawant.github.io/ownframe/). See the [website build instructions](frontend/README.md) for a local preview and the publishing steps.

`scripts/browser.sh` in ownframe-examples builds a wasm canvas preview. `-web` is a loopback PNG debugger. The capability matrix is in [documentation/platforms.md](documentation/platforms.md).

## Why ownframe exists

ownframe is an experiment driven by a question: **How far can we push Go for native application development?**

I wanted to explore what it takes to build desktop and mobile interfaces with HTML and CSS while keeping application logic and rendering in Go, without bundling a full browser or JavaScript runtime. Working with [blinkless](https://github.com/chinmay-sawant/blinkless) is part of that exploration.

This is a place to learn by building: test ideas against real use cases, understand the trade-offs and limitations, and see where a lightweight, Go-first approach works and where it doesn't. AI-assisted development is part of the process too, with generated changes reviewed and tested rather than accepted on trust.

The goal isn't to claim that existing frameworks are obsolete or that every application should use this approach. It's to challenge assumptions, discover what's practical, and push my understanding of what Go can do. The direction may evolve as the experiments reveal new possibilities and constraints.

## Demo

ownframe preview. HTML and CSS layout with a layout engine written in Go, no Chromium or WebKit.

[![ownframe preview](assets/screenshots/demos/ownframe-preview.webp)](https://x.com/chinmay_sawant_/status/2106788230154871126)

[Watch the full preview on X](https://x.com/chinmay_sawant_/status/2106788230154871126)

Desktop cat overlay. Transparent, click-through cat that reports what is happening inside opencode.

[![Desktop cat overlay](assets/screenshots/demos/desktop-cat.webp)](https://x.com/chinmay_sawant_/status/2106829998409789929)

## Get started

```sh
go get github.com/chinmay-sawant/ownframe@v0.0.16
```

The root package is `ownframe`. The repository and module path use the `ownframe` name. The first tagged release at this path was `v0.0.2`, and the latest tagged release is `v0.0.16` in the `v0.0.x` preview cycle. See the [rename and migration notes](documentation/rebrand.md).

```go
package main

import (
    "context"
    "log"

    "github.com/chinmay-sawant/ownframe"
)

func main() {
    page, err := ownframe.New(ownframe.Config{
        Title:  "Hello",
        HTML:   `<h1>{{.Title}}</h1><button data-action="ok">OK</button>`,
        Width:  480,
        Height: 640,
    })
    if err != nil {
        log.Fatal(err)
    }
    view := struct{ Title string }{"Hello"}
    page.SetData(view)
    page.Handle(ownframe.Handlers{
        Click: func(_ context.Context, box ownframe.Box) error {
            if box.Action != "ok" {
                return nil
            }
            view.Title = "OK"
            page.SetData(view)
            return nil
        },
    })
    if err := ownframe.Run(context.Background(), page); err != nil {
        log.Fatal(err)
    }
}
```

For real apps, prefer `ownframegen` (`cmd/ownframegen`) over passing raw `html/template` strings. Current benchmarks show that compiling `.html` templates into Go ahead of time is much faster, avoids `html/template` reflection, generates typed ID and `data-action` constants, and gives you a fluent `PatchBuilder` for batched in-place updates with `RetainState: true`.

```sh
go run github.com/chinmay-sawant/ownframe/cmd/ownframegen \
  -in view.html -out view_gen.go -pkg main -type AppView
```

See the [ownframegen guide](documentation/codegen.md) and [ownframe-examples/codegen](https://github.com/chinmay-sawant/ownframe-examples/tree/master/codegen) for the full setup, including `-bind` mode for existing Go view structs.

On Wayland, copy and paste use a built-in client for `ext-data-control` / `wlr-data-control` where the compositor offers them (for example wlroots-based compositors). Compositors that do not advertise them, such as GNOME Mutter and Weston in WSLg, fall back to `wl-copy` and `wl-paste` from `wl-clipboard` on PATH. X11, Windows, and macOS with cgo use the OS clipboard. Tests call `UseMemory`. See [clipboard.md](documentation/clipboard.md).

## Run the demos

The examples live in [ownframe-examples](https://github.com/chinmay-sawant/ownframe-examples). Clone it next to this checkout:

```sh
git clone https://github.com/chinmay-sawant/ownframe-examples
cd ownframe-examples
go run ./login              # desktop native
go run ./ops-console        # five-screen yard ops
go run ./builder/ui-builder # component gallery
go run ./login -web         # PNG debugger preview
go run ./desktop-cat        # desktop native overlay
sh scripts/android-release.sh login  # Android native APK
sh scripts/browser.sh                # wasm canvas preview
```

Start with login and ops-console, and try ui-builder for the component set. The login demo accepts `secret` for both fields. Brand-inspired demos are unofficial skins listed in [showcase.md](showcase.md). [All examples](https://github.com/chinmay-sawant/ownframe-examples/blob/master/readme.md), [desktop cat setup](https://github.com/chinmay-sawant/ownframe-examples/blob/master/desktop-cat/readme.md), and [Android setup](documentation/android-app-creation.md) have the details.

Nested module markers keep the website, generated site, screenshots, and development folders out of the library module archive. The examples live in their own repository.

## Documentation

Start with the [documentation index](documentation/README.md) or [feature list and limits](documentation/features.md).

- [Windows and sizing](documentation/window.md)
- [Desktop, Android, wasm preview, and Serve](documentation/platforms.md)
- [Templates and rendering](documentation/screen.md)
- [Compile-time HTML codegen (`ownframegen`)](documentation/codegen.md)
- [Forms and data binding](documentation/binding.md)
- [Theming](documentation/theming.md)
- [Packaging](documentation/packaging.md)
- [Clipboard](documentation/clipboard.md)
- [Comparisons with other UI libraries](documentation/compare-syntax.md)

The screen is a laid-out page, with no live DOM, JavaScript, video, canvas, or WebGL. Currently (`v0.0.x`), ownframe ships a Go accessibility snapshot, a live Linux AT-SPI bridge (`EditableText`, focus, and activation) for Orca and Accerciser, a preview Windows UI Automation provider (`amd64` and `arm64`) validated with NVDA and Narrator, and an Android TalkBack bridge (`androidaccess` and `AccessibilityBridge`). macOS VoiceOver (`NSAccessibility`) remains unshipped and is tracked as a pre-1.0 gap in [accessibility-native.md](documentation/accessibility-native.md) and [platforms.md](documentation/platforms.md). The [feature list](documentation/features.md) records the supported behavior and remaining limits.

## Development

`make build` compiles both Go modules without linking executables. `make test` runs their tests up to four packages at a time by default, or one at a time with `make test TEST_P=1`. `make lint` runs the Go linters, maintenance tooling tests, documentation, plan, repo-size, UI-codegen, and example checks, the internal-import check, and the website lint.

The React documentation and demo website lives in [frontend/](frontend/README.md). With Node.js 22.13 or newer, run `npm ci --ignore-scripts`, `npm run build:demo`, and `npm run dev` inside `frontend/`, then open the `/ownframe/` address Vite prints.

## AI assistance

I build this repository with the help of AI coding tools. I review and test the output before it lands. Generated content can be wrong, so I treat it as a draft, not a source of truth.

## Trademarks

The examples include demos that resemble third-party products. They are unofficial and built for illustration only. This project is not affiliated with, sponsored by, or endorsed by Microsoft, Spotify, Telegram, the Tetris Company, Google, Wispr, LG Electronics, Netflix, Amazon, or Disney. Product names, marks, and artwork belong to their owners.
