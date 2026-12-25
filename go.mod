module github.com/chinmay-sawant/ownframe

go 1.26.12

require (
	github.com/chinmay-sawant/blinkless v0.2.3-0.20261224171736-8c4f78d0c624
	github.com/chinmay-sawant/skialess v0.2.1-0.20261224172041-96308fe0575c
	github.com/chinmay-sawant/skialess/ebiten v0.2.1-0.20261224172041-96308fe0575c
	github.com/hajimehoshi/ebiten/v2 v2.10.6
	golang.org/x/image v0.49.0
	golang.org/x/text v0.45.0
	golang.org/x/time v0.14.0
)

require (
	// Upstream tracking: ancient indirects below (freetype-go and
	// graphics-go 2016, xgb 2021, poly2tri-go 2017, freetype 2017,
	// rasterx 2022, scanx 2019) have no in-repo upgrade path. Track
	// upstream Ebiten and blinkless bumps; pinned hashes limit tampering.
	codeberg.org/go-pdf/fpdf v0.12.0 // indirect
	github.com/BurntSushi/freetype-go v0.0.0-20160129220410-b763ddbfe298 // indirect
	github.com/BurntSushi/graphics-go v0.0.0-20160129215708-b43f31a4a966 // indirect
	github.com/BurntSushi/xgb v0.0.0-20210121224620-deaf085860bc // indirect
	github.com/BurntSushi/xgbutil v0.0.0-20190907113008-ad855c713046 // indirect
	github.com/ByteArena/poly2tri-go v0.0.0-20170716161910-d102ad91854f // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/benoitkugler/textlayout v0.3.2 // indirect
	github.com/benoitkugler/textprocessing v0.0.6 // indirect
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.5.1 // indirect
	github.com/ebitengine/purego v0.11.3
	github.com/go-fonts/latin-modern v0.3.3 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	github.com/srwiley/scanx v0.0.0-20190309010443-e94503791388 // indirect
	github.com/tdewolff/canvas v0.0.0-20261118111642-891200a8cf2b // indirect
	github.com/tdewolff/font v0.0.0-20260822205238-d0d2f004b117 // indirect
	github.com/tdewolff/minify/v2 v2.24.17 // indirect
	github.com/tdewolff/parse/v2 v2.8.16 // indirect
	github.com/yuin/goldmark v1.8.5 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0
	modernc.org/knuth v0.6.0 // indirect
	modernc.org/token v1.1.0 // indirect
	star-tex.org/x/tex v0.7.1 // indirect
)

replace github.com/chinmay-sawant/blinkless => ../blinkless

replace github.com/chinmay-sawant/skialess => ../skialess

replace github.com/chinmay-sawant/skialess/ebiten => ../skialess/ebiten
