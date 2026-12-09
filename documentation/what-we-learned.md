# What I Learned

Notes from building GoPDFSuit, [Blinkless](https://github.com/chinmay-sawant/blinkless), and ownframe in pure Go, from an XFDF form parser to GPU-batched Kage shaders.

**TL;DR**

- Started with GoPDFSuit for an office XFDF form parser. Learned automated verification there by wiring shell scripts and local `veraPDF` checks directly into the agent loop.
- Learned performance debugging with Go `pprof`, moving from manual profile dumps to automated profiling inside `go test`.
- Built custom lint engines, Deslop and CodeHound, in Rust and Go, then dropped them after 1,000+ AI-generated rules proved brittle compared to targeted agent grep checks.
- Picked Go over Rust after a two-day Rust linter test ran only **1.5x faster** in millisecond workloads while hurting readability. Familiar `pprof` tooling and GPU-bound rendering made Go the right call.
- Replaced `wkhtmltopdf` with a pure-Go renderer and split it along the browser seam: [Blinkless](https://github.com/chinmay-sawant/blinkless) turns HTML and CSS into a display list, and ownframe handles windows, accessibility, input, and GPU replay.
- Turned the CSS spec property list into a JSON catalog, growing from **300 properties** with periodic review passes to **777 implemented CSS properties** backed by automated rendering checks and manual animation validation.
- Chased the animation speed of frameworks like Mygo and GPUI: replaced `html/template` reflection with `ownframegen`, then moved the 3 slow Blinkless display ops out of 8 from CPU corner and raster caches to batched Kage GPU shaders, reaching **240+ FPS** on desktop, **18.6x to 375x faster** than CPU painters, with under **1 KB** of per-frame heap allocation.
- In 2026, models like Claude Sonnet 5.5 and Google's Gemini 4 Neon moved from helper tools to diagnosing real bottlenecks on their own. Gemini 4 Neon tracked down the `html/template` bottleneck by itself and suggested building `ownframegen`.
- Before GPT-6 I leaned heavily on agent skills, but afterward a clean codebase and stronger models made most skills unnecessary. Even so, models still default to unoptimized logic with extra heap allocations, so profiling and deciding how far to optimize remain the developer's job.
- Built as a side project in evenings and weekends over **69 calendar days**, from October 1, 2026 to December 8, 2026, covering `ownframe`, [Blinkless](https://github.com/chinmay-sawant/blinkless), and [own-code](https://github.com/chinmay-sawant/own-code) in roughly **170 to 255 hours** of part-time effort.

Click any topic below to expand the full notes.

<details name="what-i-learned">
<summary>Backstory: GoPDFSuit, automated verification, and pprof</summary>

This work started before ownframe with GoPDFSuit.

- **From Copilot in 2024 to OpenCode in 2025.** In 2024 I worked with GitHub Copilot alongside Gemini, GPT-4o, and Claude 3.5 and 3.7. Everything was manual wiring. In 2025 I moved to OpenCode with open models as agent workflows improved. My company needed a simple XFDF form parser for a Go project, so I decided to build GoPDFSuit in-house.
- **Automated verification with shell scripts and veraPDF.** Early on I tested every PDF change by hand, which took far too long. On GoPDFSuit I discovered verifiable loops: I wrote shell scripts that the model could invoke directly, running a local `veraPDF` install against generated PDF paths to check validity automatically.
- **Frontend reality check.** I was not good at frontend work, and the models at the time were worse. The GoPDFSuit frontend came out rough, though I pushed it as far as I could.
- **Profiling with pprof.** As the PDF parser and byte writers grew more complex, guessing at bottlenecks stopped working. I had been taking `pprof` dumps manually before realizing I could trigger profiling straight from `go test` and use those profiles to guide fixes.

</details>

<details name="what-i-learned">
<summary>The linter detour: verifiable systems, Deslop, and CodeHound</summary>

After GoPDFSuit, I watched a couple of AI Engineer talks on verifiable systems. Once I cut through the jargon, the core idea was simple: split a system into small, achievable pieces that compound into the full application, and give the model an automated check for every piece.

To test that idea, I built custom lint engines, Deslop and CodeHound, using OpenCode with open-source models after stepping away from Opus 4.6. I first wrote Deslop in Rust because people on Reddit kept pointing to Rust speed, then converted it to Go as GoSlop because Go fit the logic better and was easier to maintain.

What broke was rule maintenance. Deslop grew past **1,000 rules**, almost all AI-generated, and most of them did not work reliably. Spending time debugging and verifying a thousand brittle static rules made no sense when an AI agent can find those patterns much faster on demand using grep and targeted checks. I dropped Deslop, GoSlop, and CodeHound and went back to GoPDFSuit.

</details>

<details name="what-i-learned">
<summary>Why not Rust?</summary>

That two-day Rust linter experiment settled the language choice for ownframe. I built the whole app in two days, so getting something working was not the issue. The developer experience was rough.

Rust was faster, roughly **1.5x faster** on that linter. On millisecond-range workloads, that gap was not big enough to justify the tradeoff. Go was easier to build with, and the resulting code was far easier to read. Rust code gets dense and hard to follow quickly, whereas Go interfaces and flat structure keep the whole application understandable when you come back to it later.

I already had hands-on experience with Go's `pprof` profiling tools, and for ownframe most of the heavy rendering work runs on the GPU anyway. My initial bet was that Go would not be the bottleneck for this kind of app. Looking at the frame times and latency we ended up with, that bet held up.

</details>

<details name="what-i-learned">
<summary>From wkhtmltopdf to splitting Blinkless and ownframe</summary>

GoPDFSuit was almost finished, except two features still relied on `wkhtmltopdf`: HTML-to-PDF and HTML-to-image. Someone asked why not build a pure-Go alternative, so I started building `gowkhtmltopdf`.

While working on it, I realized this was no longer a simple HTML parser. I was building a rendering engine doing the same kind of layout work Blink does inside Chrome. My mental model of Chrome was straightforward: a window takes a URL, fetches the HTML body, parses it, lays it out, and paints it.

I split the project along that seam:

- [Blinkless](https://github.com/chinmay-sawant/blinkless) parses HTML and CSS and outputs a flat display list, the same role Blink plays in Chrome.
- ownframe wraps that display list with native windows, input, Go handlers, retained patching, and GPU replay.

At first I assumed ownframe would be simple because it only needed to render local HTML files. Once real screens came in, two hard requirements showed up immediately: **accessibility** so desktop and mobile UIs work with screen readers, and **performance** so scrolling and live updates stay fast.

</details>

<details name="what-i-learned">
<summary>Building a 777-property CSS catalog and verifying visuals</summary>

I wanted to know how Blink decides which CSS properties to implement, so I looked up the CSS drafts and MDN property reference and turned the full list into a JSON catalog.

I started slowly with roughly **300 properties** so I could run periodic review and cleanup passes with agent skills and keep the codebase healthy. Once the foundation held up, I expanded to **777 implemented CSS properties** across the 785-row catalog, leaving only 8 intentionally ignored.

Applying the verifiable-systems idea to CSS rendering was harder because models cannot easily see what got painted on screen. For animations, I wrote explicit behavior descriptions of what should happen and validated them manually. For static layout, SVG rendering, and rasterization, the automated verification loops and `pprof` profiling habits from GoPDFSuit paid off and let me verify changes reliably.

</details>

<details name="what-i-learned">
<summary>Why I added Kage GPU shaders</summary>

When I compared ownframe against other native UI frameworks like Mygo and GPUI, they were noticeably faster on animated screens. I went looking for the bottleneck one layer at a time.

- **Replacing `html/template` with `ownframegen`.** At first I used Go's standard `html/template`, which relies on runtime reflection and slowed down frequent updates. I built `ownframegen`, a compile-time HTML code generator in `cmd/ownframegen`, to compile `.html` templates straight into `strings.Builder` calls and typed DOM patches with no reflection.
- **Finding the real bottleneck in 8 Blinkless ops.** Even after removing template overhead, drawing remained slow during animations. One design choice in Blinkless saved the day here: Blinkless compiles all **777 implemented CSS properties** down to just **8 `DisplayOp` kinds** in `*layout.Display`. Five of those kinds were already GPU-backed or isolated: `DisplayOpText` and bullets on Ebiten's glyph atlas, `DisplayOpImage` textures, blend and backdrop-blur layer groups already running Kage shaders, `DisplayOpPath`, and `DisplayOpGridRun`.
- **What the slow path actually was.** The remaining **3 op kinds**, `DisplayOpFillRect`, `DisplayOpStrokeRect`, and `DisplayOpLine`, were painted through per-op **CPU corner and raster caches** in `internal/replay` (`corner_cache.go` and `raster_cache.go`) paired with **256 px offscreen tile-grid repainting** in `internal/window/replay_tile.go`. Whenever sizes, radii, or colors animated every frame, those caches thrashed, allocated megabytes per frame, and uploaded fresh textures to the atlas on every tick.
- **The prototype test that settled it.** Because only those 3 ops needed an upgrade, I asked the model to build a small prototype benchmark comparing the CPU-cached path against a single batched Kage SDF shader draw call. The jump was huge: hundreds of times faster on dense animated scenes, up to **375x faster** on Windows DirectX 11 offscreen runs and **316.8x faster** uncapped in a visible window at 1,136 elements reaching **751.4 FPS**, while dropping per-frame heap allocations from megabytes down to under **1 KB**.

Ebitengine compiles the same Kage shader code to DirectX 11, OpenGL, Metal, OpenGL ES, and WebGL out of the box:

- On Windows DirectX 11, batched Kage replay holds **4.3 to 4.8 ms per frame** from 240 to 2,400 animated elements, **18.6x to 375x faster** than legacy per-op painters, with under **1 KB** of heap allocation per frame.
- In visible windows, the batched path holds 144 Hz monitor refresh and clears **240+ FPS** easily, reaching **751.4 FPS uncapped** at 1,136 elements compared to 2.4 FPS on the legacy path.
- On Android Pixel 7 with OpenGL ES, the same Kage shaders reach **88.3 FPS** at 240 elements, **9.0x faster** than legacy painters.

See [GPU-batched replay architecture](gpu-rendering-architecture.md) and [BENCHMARKS.md](../BENCHMARKS.md) for the full measurements.

</details>

<details name="what-i-learned">
<summary>How much AI has improved in 2026</summary>

The jump in 2026 models, especially **Claude Sonnet 5.5** and Google's **Gemini 4 Neon**, has been huge compared to where this project started in 2024.

The clearest example for me was the `ownframegen` bottleneck. I did not point Gemini 4 Neon to a specific file or tell it what to rewrite. I just asked it to find what was slowing down HTML generation. It investigated the codebase on its own, traced the bottleneck back to Go's `html/template` library, and suggested writing a dedicated compile-time HTML parser and code generator instead. That single diagnosis led directly to `ownframegen`.

</details>

<details name="what-i-learned">
<summary>What I learned about working with AI</summary>

Before **GPT-6**, I relied on agent skills for most of my workflow to keep model output aligned with the repo. After that jump, I barely needed skills anymore. The codebase was already structured well enough on its own, and the newer models picked up its patterns and complemented the existing architecture without extra prompting.

Even with much stronger models, the code they produce by default is rarely optimized. The logic works, yet it still introduces extra heap allocations and slower hot paths that the model does not flag on its own. Left alone, models reach for the straightforward implementation rather than the fast one.

Fixing those paths still takes profiling with tools like `pprof`, reading the numbers, and pushing back. That is where the developer's judgment matters: knowing how far an optimization is worth taking, what tradeoffs make sense, and which approach actually fits the application.

</details>

<details name="what-i-learned">
<summary>How much time this took as a side project</summary>

ownframe was never a full-time project. I worked on it whenever I had free time outside my day job: usually **1 to 2 hours** on weekday evenings, and longer full-day stretches on weekends.

Looking at the git timeline from the first commit on **October 1, 2026** through **December 8, 2026**:

- **Calendar span:** **69 days**, just over two months.
- **Active days:** commits landed on **67 of those 69 days**, split across **47 weekdays** and **20 weekend days**, totaling **1,235 commits**.
- **Estimated hours:** at 1 to 2 hours on active weekdays and 6 to 8 hours on heavier weekend days, the total comes out to roughly **170 to 255 hours** of side-project time, about **4 to 6 weeks** of full-time equivalent effort.

That pace is a big reason the AI-assisted workflow mattered here. Within that same 69-day window of evenings and weekends, I also built [Blinkless](https://github.com/chinmay-sawant/blinkless) from October 8, 2026 onward and dogfooded ownframe by building [own-code](https://github.com/chinmay-sawant/own-code) starting October 30, 2026, a desktop code viewer and review app with a file explorer, in-place editor, diff review, git history, search, and Markdown preview. Getting a 777-property CSS engine, Kage GPU batcher, `ownframegen`, Android support, native accessibility bridges, and a working code editor to this stage in two months of part-time work would not have been realistic by hand.

</details>

<details name="what-i-learned">
<summary>How AI coding tools changed the workflow</summary>

In 2024, AI coding assistants were far less capable on multi-package systems work. GitHub Copilot with Gemini, Claude 3.5 and 3.7, and GPT-4o helped with isolated functions, but larger architectural changes still required heavy manual wiring and manual testing.

In 2025, agentic workflows and newer models made a noticeable jump. Pairing OpenCode with verifiable scripts, `pprof` benchmarks, and periodic code-review passes made it practical for a solo developer to iterate on a pure-Go CSS engine, Kage GPU batcher, `ownframegen` compile-time HTML codegen, and native accessibility bridges, with every change reviewed and backed by tests.

</details>
