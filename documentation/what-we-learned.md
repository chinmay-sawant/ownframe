# What I Learned

Notes from building ownframe and [Blinkless](https://github.com/chinmay-sawant/blinkless) in pure Go, from the first HTML parser to GPU-batched Kage shaders.

**TL;DR**

- Started from a 2024 Go HTML-to-PDF renderer built in a month, which proved Go could handle HTML and CSS layout without a browser.
- Picked Go over Rust after a two-day Rust linter test ran only **1.5x faster** in millisecond workloads while hurting readability and developer experience. Rendering is GPU-bound anyway.
- Split layout into [Blinkless](https://github.com/chinmay-sawant/blinkless) once cascade, flexbox, grid, and text shaping outgrew the app layer.
- Moved rects, borders, and lines to batched Kage GPU shaders, reaching **240+ FPS** on desktop, **18.6x to 375x faster** than CPU painters, with under **1 KB** of per-frame heap allocation.
- Agentic coding tools in 2025 made it practical for one developer to iterate on a CSS engine, GPU batcher, codegen, and native accessibility bridges with tests and benchmarks backing every change.

Click any topic below to expand the full notes.

<details name="what-i-learned">
<summary>Where it started: a Go PDF renderer</summary>

This work started about a year before ownframe, during an office project in 2024. I needed an HTML-to-PDF pipeline in Go, so I built a Go PDF suite from scratch in roughly a month. Building that renderer proved that Go could parse HTML, apply CSS rules, and compute box layout without embedding a browser. That same idea later grew into rendering live interactive windows instead of static pages.

</details>

<details name="what-i-learned">
<summary>Why not Rust?</summary>

Before committing to Go, I ran an experiment with Rust on a parser and linter project. I built the whole app in two days, so getting something working was not the issue. The developer experience was rough.

Rust was faster, roughly **1.5x faster** on that linter. On millisecond-range workloads, that gap was not big enough to justify the tradeoff. Go was easier to build with, and the resulting code was far easier to read. Rust code gets dense and hard to follow quickly, whereas Go interfaces and flat structure keep the whole application understandable when you come back to it later.

For ownframe specifically, most of the heavy rendering work runs on the GPU. My initial bet was that Go would not be the bottleneck for this kind of app. Looking at the frame times and latency we ended up with, that bet held up.

</details>

<details name="what-i-learned">
<summary>Splitting the HTML and CSS engine out of the app</summary>

Early on I assumed I only needed a small HTML and CSS parser: split markup by tag, parse a stylesheet, and draw the boxes. Both the HTML parser and the CSS implementation lived inside the same application at first.

As real screens demanded cascade rules, flexbox, grid, text shaping, and hundreds of CSS properties, keeping layout mixed with windowing and app state became hard to reason about. Separating layout into its own library created [Blinkless](https://github.com/chinmay-sawant/blinkless) (HTML and CSS in, a flat drawing list out) and let ownframe focus on windows, input, Go handlers, retained patching, and GPU replay.

</details>

<details name="what-i-learned">
<summary>Kage GPU shaders beat per-op CPU painters</summary>

Ebitengine supports Kage shaders out of the box and compiles the same shader code to DirectX 11, OpenGL, Metal, OpenGL ES, and WebGL. Early ownframe versions painted rounded rects and borders through per-op CPU corner and raster caches, which thrashed under animation and created heavy GC pressure.

Switching rects, borders, and lines to batched Kage SDF shaders delivered the largest rendering win in the project:

- On Windows DirectX 11, batched Kage replay holds **4.3 to 4.8 ms per frame** from 240 to 2,400 animated elements (**18.6x to 375x faster** than legacy per-op painters) while cutting per-frame heap allocations from megabytes down to under **1 KB**.
- In visible windows, the batched path holds 144 Hz monitor refresh and clears **240+ FPS** easily (up to **751 FPS uncapped** at 1,136 elements, compared to 2.4 FPS on the legacy path).
- On Android (Pixel 7, OpenGL ES), the same Kage shaders reach **88.3 FPS** at 240 elements (**9.0x faster** than legacy painters).

Because Ebitengine already gives you portable GPU shaders by default, batching through Kage is the path to bet on. See [GPU-batched replay architecture](gpu-rendering-architecture.md) and [BENCHMARKS.md](../BENCHMARKS.md) for the full measurements.

</details>

<details name="what-i-learned">
<summary>How AI coding tools changed the workflow</summary>

When I started, AI coding assistants were far less capable on multi-package systems work. I worked with GitHub Copilot alongside models like Gemini 2.5 Pro, Claude 3.5, and GPT-4o. They helped with isolated functions, but larger architectural changes still required a lot of manual wiring.

In 2025, agentic workflows and newer models made a noticeable jump. Adopting tools like OpenCode made it practical for a solo developer to iterate on a pure-Go CSS engine, Kage GPU batcher, compile-time HTML codegen (`ownframegen`), and native accessibility bridges, while keeping every change reviewed and backed by tests and benchmarks.

</details>
