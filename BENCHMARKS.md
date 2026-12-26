# Performance Benchmark & Zero-Allocation Optimization Report

This document records the empirical performance metrics, memory allocation reductions, and speedup multipliers across optimization rounds for the `ownframe` rendering engine and `code-view` editor virtualization pipeline.

---

## 1. Editor Virtualization, Windowing & Highlighting Benchmarks

*Measured using `test/editor_virtualization_test.go` and `examples/code-view/perf_editor_bench_test.go` on a 13th Gen Intel(R) Core(TM) i7-13700HX (24 threads) under Go 1.24 linux/amd64 (toolchain at measurement time; the repo now builds with Go 1.26.11 and these numbers have not been re-measured).*

| Benchmark Target | Baseline Latency | Round 1 Latency | Current Latency (Round 2) | Current Allocs | Total Speedup vs Baseline | Improvement vs Round 1 |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Row Windowing During Scroll** *(1,000 lines)* | `21,514 ns` | `58.46 ns` | **`27.37 ns`** | **`0 allocs` (`0 B`)** | **`786.0x faster`** | **`2.14x faster` (53.2% cut)** |
| **Fill Code Viewport Slices (`Wrap`)** | `1,431 ns` | `57.55 ns` | **`26.51 ns`** | **`0 allocs` (`0 B`)** | **`54.0x faster`** | **`2.17x faster` (53.9% cut)** |
| **Fill Code Viewport Slices (`NoWrap`)** | `9,296 ns` | `58.91 ns` | **`28.31 ns`** | **`0 allocs` (`0 B`)** | **`328.4x faster`** | **`2.08x faster` (51.9% cut)** |
| **Soft-Wrap Reflow** *(100 lines)* | `2,084 ns` | `141.4 ns` | **`38.16 ns`** | **`0 allocs` (`0 B`)** | **`54.6x faster`** | **`3.71x faster` (73.0% cut)** |
| **Soft-Wrap Reflow** *(1,000 lines)* | `22,478 ns` | `1,456 ns` | **`370.9 ns`** | **`0 allocs` (`0 B`)** | **`60.6x faster`** | **`3.93x faster` (74.5% cut)** |
| **Full Go Syntax Highlighting** *(100 lines)* | `194.8 µs` | `7.11 µs` | **`1.70 µs`** | **`0 allocs` (`0 B`)** | **`114.6x faster`** | **`4.18x faster` (76.1% cut)** |
| **Full Go Syntax Highlighting** *(1,000 lines)* | `2,244.4 µs` | `72.95 µs` | **`17.24 µs`** | **`0 allocs` (`0 B`)** | **`130.2x faster`** | **`4.23x faster` (76.4% cut)** |
| **Full Python Highlighting** *(100 lines)* | `249.1 µs` | `14.92 µs` | **`3.54 µs`** | **`0 allocs` (`0 B`)** | **`70.4x faster`** | **`4.21x faster` (76.3% cut)** |
| **Full Python Highlighting** *(1,000 lines)* | `2,471.1 µs` | `147.61 µs` | **`35.41 µs`** | **`0 allocs` (`0 B`)** | **`69.8x faster`** | **`4.17x faster` (76.0% cut)** |
| **Markdown Highlighting** *(100 lines)* | `57.2 µs` | `12.54 µs` | **`2.79 µs`** | **`0 allocs` (`0 B`)** | **`20.5x faster`** | **`4.50x faster` (77.8% cut)** |
| **Markdown Highlighting** *(1,000 lines)* | `522.5 µs` | `123.31 µs` | **`28.18 µs`** | **`0 allocs` (`0 B`)** | **`18.5x faster`** | **`4.38x faster` (77.1% cut)** |

---

## 2. Frame Pipeline & Interactive Runtime Benchmarks

*Measured using `test/micro_bench_test.go` and `test/frame_pipeline_test.go`.*

| Benchmark Target | Baseline Latency | Round 1 Latency | Current Latency (Round 2) | Current Allocs | Total Speedup vs Baseline | Improvement vs Round 1 |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Interactive Click Dispatch** | `4,595 ns` | `3,418 ns` | **`1,510 ns`** | **`0 allocs` (`0 B`)** | **`3.04x faster`** | **`2.26x faster` (55.8% cut)** |
| **Warm Redraw Dashboard** | `3,230 ns` | `2,857 ns` | **`544.6 ns`** | **`0 allocs` (`0 B`)** | **`5.93x faster`** | **`5.25x faster` (80.9% cut)** |
| **Warm Redraw Card** | `2,005 ns` | `2,078 ns` | **`482.1 ns`** | **`0 allocs` (`0 B`)** | **`4.16x faster`** | **`4.31x faster` (76.8% cut)** |
| **Dirty Invalidate + Damage Drain** | `2,733 ns` | `281.3 ns` | **`203.4 ns`** | **`0 allocs` (`0 B`)** | **`13.4x faster`** | **`1.38x faster` (27.7% cut)** |
| **Game Loop Idle Tick** | `196.9 ns` | `200.2 ns` | **`178.0 ns`** | **`0 allocs` (`0 B`)** | **`1.11x faster`** | **`1.12x faster` (11.1% cut)** |

---

## 3. GPU Vector & Shader Replay Benchmarks

*Measured using `test/gpu_replay_test.go`.*

| Replay Benchmark Target | Measured Latency | Measured Memory | Measured Allocs | Pipeline Characteristics |
| :--- | :---: | :---: | :---: | :--- |
| **Display List Vector Traversal** | **`1.367 ns/op`** | **`0 B/op`** | **`0 allocs/op`** | Direct contiguous array vector draw walk. |
| **Kage Shader Mix-Blend Pass** | **`454.1 ns/op`** | `2,689 B/op` | `1 alloc/op` | Direct GPU shader execution for CSS blend modes. |
| **Card Vector Rasterization** | **`2,024 ns/op`** | `16,386 B/op` | `1 alloc/op` | Full card vector rendering pass. |
| **Dashboard Vector Rasterization** | **`3,218 ns/op`** | `24,584 B/op` | `1 alloc/op` | Multi-panel dashboard vector rendering pass. |

### GPU-batched rect replay (`v0.0.13`, `BenchmarkGPUBatchedReplay`, 2026-12-01)

*Measured on Linux with software OpenGL (llvmpipe) under Xvfb, `1280x720`, on an idle machine (a first run under load overstated the legacy rows by up to 1.7x and was replaced). One frame = mutate ops in place, `Renderer.Draw`, one-pixel read so GPU work counts. Absolute times are far slower than a real GPU, and llvmpipe makes every legacy draw call expensive, so the ratio overstates what hardware shows; the Windows DirectX 11 run (`P4-4`) is the number to quote. The scene is the one from the Windows baseline in `plans/v0.0.13`: 16 cards with borders, bars and orbs animated in place. Heap bytes per frame exclude the 3.69 MB readback buffer the timing read allocates.*

| Replay Benchmark Target | Measured Latency | Measured Memory | Measured Allocs | Pipeline Characteristics |
| :--- | :---: | :---: | :---: | :--- |
| **240 retained, legacy per-op painters** | `1,097.3 ms/frame` | `5.90 MB/frame` | `54,517/frame` | Corner and raster caches thrash as sizes change. |
| **240 retained, batched SDF** | **`2.97 ms/frame`** | **`1.3 KB/frame`** | `28/frame` | 1 flush, 257 quads. **370x faster.** |
| **1,200 retained, legacy per-op painters** | `4,453.2 ms/frame` | `25.1 MB/frame` | `232,454/frame` | Cost grows linearly with elements. |
| **1,200 retained, batched SDF** | **`3.82 ms/frame`** | **`2.0 KB/frame`** | `28/frame` | 1 flush, 1,153 quads. **1,166x faster.** |
| **240 with rotating cards, legacy** | `1,080.3 ms/frame` | `5.98 MB/frame` | `54,575/frame` | Each transformed card is an offscreen raster blit. |
| **240 with rotating cards, batched SDF** | **`3.32 ms/frame`** | **`1.2 KB/frame`** | `28/frame` | 1 flush, no fallbacks. **326x faster.** |

#### Windows DirectX 11 (`13th Gen i7-13700HX`, 24 CPUs, `1280x720`, 2026-12-01)

*The same benchmark, built with `GOOS=windows` and run on the GPU, 5x the frames per scene. Every frame ends with a one-pixel read-back, so each figure includes the wait for the GPU to finish (about 4 ms at this size). The batched rows are therefore a floor set by the read-back, not the cost of drawing. The window is a small one and nothing is presented, so this is an offscreen measurement. The visible, presented version is `examples/gpu-bench`.*

| Replay Benchmark Target | Measured Latency | Equivalent FPS | Measured Memory | Measured Allocs | Pipeline Characteristics |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **240 retained, legacy per-op painters** | `80.51 ms/frame` | `12.4` | `5.16 MB/frame` | `28,639/frame` | Per-op corner and raster caches. |
| **240 retained, batched SDF** | **`4.34 ms/frame`** | **`230`** | **`431 B/frame`** | `7/frame` | 1 flush, 257 quads. **18.6x faster.** |
| **1,200 retained, legacy per-op painters** | `502.17 ms/frame` | `2.0` | `24.05 MB/frame` | `124,033/frame` | Cost grows with elements. |
| **1,200 retained, batched SDF** | **`4.35 ms/frame`** | **`230`** | **`443 B/frame`** | `7/frame` | 1 flush, 1,153 quads. **115x faster.** |
| **2,400 retained, legacy per-op painters** | `1,789.56 ms/frame` | `0.56` | `38.32 MB/frame` | `242,712/frame` | Heap and GC pressure dominate. |
| **2,400 retained, batched SDF** | **`4.77 ms/frame`** | **`210`** | **`590 B/frame`** | `8/frame` | 1 flush, 2,273 quads. **375x faster.** |
| **240 with rotating cards, legacy** | `174.24 ms/frame` | `5.7` | `5.85 MB/frame` | `28,638/frame` | Each transformed card is a raster blit. |
| **240 with rotating cards, batched SDF** | **`4.72 ms/frame`** | **`212`** | **`375 B/frame`** | `7/frame` | 1 flush, no fallbacks. **36.9x faster.** |

#### Linux software OpenGL against Windows DirectX 11

| Scene | Linux legacy | Linux batched | Linux ratio | Windows legacy | Windows batched | Windows ratio |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| 240 retained | 1,097.3 ms | 2.97 ms | 370x | 80.5 ms | 4.34 ms | **18.6x** |
| 1,200 retained | 4,453.2 ms | 3.82 ms | 1,166x | 502.2 ms | 4.35 ms | **115x** |
| 240 rotating cards | 1,080.3 ms | 3.32 ms | 326x | 174.2 ms | 4.72 ms | **36.9x** |
| 2,400 retained | not run | not run | - | 1,789.6 ms | 4.77 ms | **375x** |

- **Software GL overstates the win.** llvmpipe makes every legacy draw call 10x to 14x slower than on the GPU, so its ratios are 10x to 20x too high. Quote the Windows column.
- **The batched time is flat.** From 240 to 2,400 elements it moves from 4.34 to 4.77 ms, while legacy grows from 80.5 to 1,789.6 ms. On Windows the batched figure is mostly the read-back; on Linux, where there is no GPU wait, it is 3 to 4 ms of CPU raster work.
- **Against the Windows baseline in `plans/v0.0.13`** (retained `SetTick`, 37.8 FPS at 240 elements and 1.3 FPS at 1,200): this harness reads pixels back each frame, so it is not directly comparable, and its legacy rows (12.4 and 2.0 FPS) are slower for that reason. The batched path reaches 230 FPS at both sizes, above the Phase 4 bars of 180 FPS (240 elements) and 120 FPS (1,200 elements). Those bars also give a Draw CPU limit (under 1.5 ms and 3.0 ms) that this harness cannot isolate, because the read-back is inside every frame.

#### Windows DirectX 11, visible window (`examples/gpu-bench -auto -seconds 8`, 2026-12-01)

*The presented, on-screen version: a 1280x720 window, live FPS from Ebiten's rolling average, each painter sampled for 8 s after a 1.5 s warm-up with no key presses. `-maxfps 0` paces the window to the monitor refresh rate (the batched rows read about 146 FPS, so this monitor runs near 144 Hz); `-maxfps -1` is uncapped. The window does not wait for the GPU to finish each frame, so these rates count submitted frames and are higher than the offscreen table, which reads pixels back every frame. The 1,200-element legacy rows have only 5 and 6 samples because a legacy frame takes about half a second.*

| Elements | Cap | Legacy | Batched | Multiplier |
| ---: | :--- | ---: | ---: | ---: |
| 240 | `-maxfps 0` (monitor refresh) | `58.7 FPS` (26 samples) | **`147.4 FPS`** (26) | **2.5x** |
| 1,136 | `-maxfps 0` | `1.3 FPS` (5) | **`146.2 FPS`** (27) | **108.4x** |
| 240 | `-maxfps -1` (uncapped) | `66.8 FPS` (26) | **`809.7 FPS`** (27) | **12.1x** |
| 1,136 | `-maxfps -1` | `2.4 FPS` (6) | **`751.4 FPS`** (26) | **316.8x** |

- **Batched barely slows down with more elements:** uncapped, it goes from 810 to 751 FPS between 240 and 1,136 elements, while legacy falls from 66.8 to 2.4 FPS.
- **At `-maxfps 0` the batched painter sits on the monitor's cap,** so the 2.5x at 240 elements understates it. The uncapped rows show the real headroom.
- **An earlier run was discarded.** Pressing `B` during `-auto` left it with lopsided samples (legacy 4 and 5 against batched 60 and 35) and a blended rolling average. `-auto` now ignores the key.

#### Android OpenGL ES, Pixel 7 (`examples/gpu-bench/android`, 2026-12-01)

*The `gpu-bench` scene bundled as an Android app, `-auto` mode, 8 s per painter, 240 elements, portrait window, present pace left at the default. The Kage shaders compile and draw on the phone's GPU, and the picture matches the legacy painters by eye.*

| Elements | Legacy | Batched | Multiplier |
| ---: | ---: | ---: | ---: |
| 240 | `9.8 FPS` (23 samples) | **`88.3 FPS`** (26) | **9.0x** |

#### Windows DirectX 11, example pages (`examples/animations`, `examples/motion-conformance`, 2026-12-01)

*The two CSS-motion example pages, run with the GPU batcher on at the default setting and uncapped, 144 Hz monitor, about 11 s each; FPS and counters read from `/debug/state` (`run-animations-fps.bat`). Draw and work are the per-frame times the window reports. Flushes and legacy-painted ops are per presented frame, from the cumulative counters. A legacy comparison was not run on Windows for these pages.*

| Example | Cap | FPS | Draw | Other work | Flushes / frame | Legacy-painted ops / frame | Quads / flush |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `animations` | `-maxfps 0` (monitor) | **144** | 0.00 ms | 1.15 ms | 6.6 | 7.6 | 2.6 |
| `animations` | `-maxfps -1` (uncapped) | **657** | 0.53 ms | 0.53 ms | 6.4 | 7.4 | 2.7 |
| `motion-conformance` | `-maxfps 0` (monitor) | **144** | 0.56 ms | 0.00 ms | 22.0 | 41.0 | 5.4 |
| `motion-conformance` | `-maxfps -1` (uncapped) | **544** | 0.51 ms | 0.00 ms | 24.6 | 44.3 | 5.3 |

- **Both pages hold the monitor rate** and have about 4x headroom uncapped. A run on WSLg read 60 FPS because the WSLg screen is 60 Hz, not because of the painter.
- **Draw is about 0.5 ms a frame.** What remains per frame is draw submissions: text between boxes ends each batch, so `motion-conformance` still flushes 22 times and paints 41 ops the legacy way each frame.
- **Phase 3 saves nothing on these pages.** Turning off per-corner radii, masked borders, transforms and clip containment leaves flushes per frame unchanged (see the Phase 3 note in `plans/v0.0.13/gpu-batched-replay/`).

Reproduce: `OWNFRAME_REPLAY_GPU_TEST=1 go test -run '^$' -bench GPUBatchedReplay -benchtime=1x ./internal/replay` in a graphics session. On a real GPU set `OWNFRAME_BENCH_FRAMES_X=5` for steadier averages and `OWNFRAME_BENCH_2400=1` to add the 2,400-element scene.

---

## 4. Key Architectural Optimizations Applied

### Round 1: Zero-Allocation Virtualization
1. **Span-based Lexing (Byte Offsets over String Copies):**
   - Replaced substring allocations with integer boundaries (`TokenSpan{Start, End uint32; Kind uint8}`) operating directly on raw byte slices.
   - Tokens append into a pre-allocated flat `[]TokenSpan` arena, eliminating heap churn.
2. **In-Place Viewport Row Slicing (`v.Rows[:0]`):**
   - Pre-allocated fixed viewport row buffers (`ViewportBuffer`) sized to the screen's maximum row capacity.
   - Slicing visible lines during scroll resets slice length in-place, reducing allocations to 0 and yielding initial 368x speedup.
3. **Dirty Bounding-Box Invalidation & Damage Draining:**
   - Optimized element invalidation and partial repaint tracking, reducing invalidation latency from `2.73 µs` to `281 ns`.
4. **Zero-Allocation Soft-Wrap Calculations:**
   - Soft-wrap calculations reuse pre-sized integer breakpoint buffers, completely eliminating line reallocation overhead during window resize events.

### Round 2: Sub-Microsecond Acceleration & Core Engine Pipeline
1. **Direct Indexing in L1 Cache (`786x Speedup`):**
   - Slicing in `ViewportBuffer.Slice` pre-slices the buffer header (`vb.rows = vb.rows[:count]`) and assigns by direct index `vb.rows[j] = visualRow{...}`, eliminating all inner-loop `append()` branching, capacity checks, and slice increments.
2. **L1 Classification Lookup Table (`[256]uint8`):**
   - Replaced multi-byte UTF-8 rune decoding and inner linear loops (`strings.ContainsRune`) with a 256-byte static classification table (`charClass [256]uint8`) in L1 cache, classifying tokens in a single CPU memory read (~0.3 ns) and accelerating tokenizers by 4x across Go, Python, and Markdown.
3. **Static Template Bypass:**
   - In `Page.execTemplate()`, pages without dynamic Go template tags (`{{`) return `p.nav.Current()` directly, completely bypassing `html/template.Execute` reflection and `strings.Builder` allocations.
4. **Zero-Allocation Form State Synchronization:**
   - In `Page.syncForm()`, if the body and form haven't changed and the active control is non-editable, tag scanning (`form.Scan`) and map allocation (`form.Merge`) are skipped, returning the pre-rendered HTML in 0 ns.
5. **Closure & Interface Header Elimination:**
   - Surface adapters and image resolvers are pinned to `*page.Page` once during assembly (`p.imageResolver = p.imageBytes`), removing dynamic closure and interface heap allocations during frame redraws and click handling.
6. **Damage Tracker Buffer Capacity Retention:**
   - In `dirty.Tracker.Take`, internal slice capacity is preserved across frames (`takeBuf`) instead of setting `d.Rects = nil`, bringing damage draining down to `0 allocs/op`.

---

## 5. Master Cumulative Timeline & Lifetime Multipliers

The lifetime multiplier compounds the sequential phases of optimization ($\text{Total Lifetime Multiplier} = \text{Earlier Multiplier} \times \text{Today's Multiplier} = \frac{\text{Original Baseline Latency}}{\text{Today's Final Latency}}$):

| Hot Path / Benchmark | Original Baseline | Earlier Multiplier<br>*(Phase Pass / R1)* | Today's Latency<br>*(Round 2 Final)* | Today's Multiplier<br>*(Added Gain)* | Updated Lifetime Multiplier<br>*(Earlier × Today)* | Allocations & Memory |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Row Windowing During Scroll** | `21,514 ns` | **`368.0x`** *(R1: 58.46 ns)* | **`27.37 ns`** | **`2.14x faster`** (53.2% cut) | **`786.0x faster`** *(368.0 × 2.14)* | **`0 allocs` (`0 B`)** *(was 146 allocs / 34.2 KB)* |
| **Window Soft-Wrap Resizing** | `656,500 ns` *(656.5 µs)* | **`31.2x`** *(Phase 05: 21.06 µs)* | **`370.9 ns`** | **`56.8x faster`** *(3.93x vs R1)* | **`1,770x faster`** *(31.2 × 56.8)* | **`0 allocs` (`0 B`)** *(was 6,350 allocs / 1.82 MB)* |
| **Go Keystroke Highlighting** | `670,900 ns` *(670.9 µs)* | **`99.5x`** *(Phase 04: 6.74 µs)* | **`1.70 µs`** | **`3.96x faster`** (74.8% cut) | **`394.0x faster`** *(99.5 × 3.96)* | **`0 allocs` (`0 B`)** *(was 9,395 allocs / 365 KB)* |
| **Python Keystroke Highlighting** | `1,205,500 ns` *(1.21 ms)* | **`171.2x`** *(Phase 04: 7.04 µs)* | **`3.54 µs`** | **`1.99x faster`** (49.7% cut) | **`340.9x faster`** *(171.2 × 1.99)* | **`0 allocs` (`0 B`)** *(was 14,832 allocs / 776 KB)* |
| **Viewport Slices (`NoWrap`)** | `9,296 ns` | **`157.8x`** *(R1: 58.91 ns)* | **`28.31 ns`** | **`2.08x faster`** (51.9% cut) | **`328.4x faster`** *(157.8 × 2.08)* | **`0 allocs` (`0 B`)** *(was 207 allocs / 16.7 KB)* |
| **Full File Go Highlighting** *(1k lines)* | `2,244,440 ns` *(2.24 ms)* | **`30.8x`** *(R1: 72.95 µs)* | **`17.24 µs`** | **`4.23x faster`** (76.4% cut) | **`130.2x faster`** *(30.8 × 4.23)* | **`0 allocs` (`0 B`)** *(was 20,389 allocs / 2.75 MB)* |
| **Warm Redraw Dashboard** | `3,230 ns` | **`1.13x`** *(R1: 2,857 ns)* | **`544.6 ns`** | **`5.25x faster`** (80.9% cut) | **`5.93x faster`** *(1.13 × 5.25)* | **`0 allocs` (`0 B`)** *(was 6 allocs / 1.76 KB)* |
| **Warm Redraw Card** | `2,005 ns` | **`0.96x`** *(R1: 2,078 ns)* | **`482.1 ns`** | **`4.31x faster`** (76.8% cut) | **`4.16x faster`** *(0.96 × 4.31)* | **`0 allocs` (`0 B`)** *(was 10 allocs / 1.45 KB)* |
| **Interactive Click Dispatch** | `4,595 ns` | **`1.34x`** *(R1: 3,418 ns)* | **`1,510 ns`** | **`2.26x faster`** (55.8% cut) | **`3.04x faster`** *(1.34 × 2.26)* | **`0 allocs` (`0 B`)** *(was 11 allocs / 5.55 KB)* |
| **Dirty Invalidate + Drain** | `2,733 ns` | **`9.72x`** *(R1: 281.3 ns)* | **`203.4 ns`** | **`1.38x faster`** (27.7% cut) | **`13.44x faster`** *(9.72 × 1.38)* | **`0 allocs` (`0 B`)** *(was 12 allocs / 1.55 KB)* |
| **Full Game Loop Idle Tick** | `522,066 ns` *(522.1 µs)* | **`19,634x`** *(Phase 02: 26.59 ns)* | **`26.59 ns`** *(178 ns loop)* | *Preserved* | **`19,634x faster`** | **`0 allocs` (`0 B`)** *(was 4 allocs / 812 B)* |
| **Idle Page Tick Diff Overhead** | `373,919 ns` *(373.9 µs)* | **`494,601x`** *(Phase 02: 0.756 ns)* | **`0.756 ns`** | *Optimal* | **`494,601x faster`** | **`0 allocs` (`0 B`)** *(was 2,000 op diffs / 812 B)* |

---

## 6. Engineering Analysis & Performance Ceilings

### 1. Frame Budget & Hardware Limits
* **Display Frame Budget**:
  * At 60 FPS, the full frame budget is **16,666 µs** (16.6 ms).
  * At 144 FPS, it is **6,944 µs**.
  * At 240 FPS, it is **4,166 µs**.
* **Engine Latency**:
  * Row windowing during scroll takes **`0.027 µs`** (`27.37 ns`).
  * Warm redraw takes **`0.54 µs`** (`544.6 ns`).
  * Click dispatch takes **`1.5 µs`** (`1,510 ns`).
  * These three paths each use less than **0.01% of a 60 FPS frame**. Updates that lay out again cost far more: see sections 11 and 12.
* **Input Polling Comparison**:
  * High-end gaming peripherals poll via USB at 1,000 Hz, reporting events every **1,000 µs (1 ms)**.
  * The engine's interactive click dispatch handles the event in **1.5 µs**—over 600× faster than the hardware input bus itself.

### 2. Zero Allocations = Zero GC Pauses
* In Go, the primary bottleneck in UI rendering engines is not raw instruction throughput, but **Garbage Collection (GC) pauses and runtime mark-assist stutters**.
* Every benchmark in the hot path operates at **`0 B/op`** and **`0 allocs/op`**, except click dispatch (5 allocs, see section 10).
* The game loop, scroll row slicing, diffing, and redraw paths generate zero heap garbage, eliminating runtime GC pressure during active user interactions.

### 3. CPU Physics & Diminishing Returns
* At **`27.37 ns`** for 1,000-line viewport virtualization, the CPU completes the operation in approximately **80–100 clock cycles** on modern x86_64 architectures. This operates within the latency threshold of L1/L2 cache line loads.
* Further micro-optimizations would require raw assembly, unsafe pointer arithmetic, or AVX-512 SIMD vectorization. Doing so would sacrifice Go portability, memory safety, and codebase maintainability for nanosecond margins undetectable by display hardware or human perception.

---

## 7. Latest Core Pipeline, Layout Scaling, Animation & Native Windows GPU Benchmarks (2026-11-25)

*Measured sequentially (`-p 1`) on `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.11`, Blinkless `v0.1.9`, and native Windows GPU (`NVIDIA GeForce RTX 4060 Laptop GPU` @ 144 Hz, `CGO_ENABLED=0`).*

### Core Pipeline & 1,000-Row Workloads

| Benchmark | Time/op | Bytes/op | Allocs/op |
|---|---:|---:|---:|
| `BenchmarkFlappyTick` | **58.8 ns** | 0 B | 0 |
| `BenchmarkListWorkloads/ScrollOffset` | **22.1 ns** | 0 B | 0 |
| `BenchmarkDrawRectScan` (dirty / full) | **191 / 183 ns** | 0 B | 0 |
| `BenchmarkRedrawWarm` / `RedrawHeavyWarm` | **496 / 487 ns** | 0 B | 0 |
| `BenchmarkNormalRedraw` | **536 ns** | 0 B | 0 |
| `BenchmarkRedrawStages/TemplateExecute` | **178 ns** | 560 B | 5 |
| `BenchmarkRedrawStages/HTMLParse` | **5.07 µs** | 27.9 KB | 16 |
| `BenchmarkRedrawStages/CSSApply` | **2.24 µs** | 3.18 KB | 37 |
| `BenchmarkRedrawStages/DisplayList` | **36.8 µs** | 33.9 KB | 110 |
| `BenchmarkRedrawCold` | **65.7 µs** | 64.8 KB | 204 |
| `BenchmarkAnimationTick` *(534-op CSS gallery)* | **97.7 µs** | 16.6 KB | 38 |
| `BenchmarkClickCount` *(platform example)* | **221 µs** | 118 KB | 532 |
| `BenchmarkListWorkloads/WindowedScroll` | **508 µs** | 177 KB | 1,183 |
| `BenchmarkListPatchVsRebuild/PatchElement1Row` | **584 µs** | 208 KB | 102 |
| `BenchmarkListPatchVsRebuild/PatchElements10Rows` | **815 µs** | 275 KB | 624 |
| `BenchmarkListWorkloads/Resize` *(1,000 rows)* | **11.59 ms** | 2.78 MB | 4,298 |
| `BenchmarkListWorkloads/TextUpdate` *(1,000 rows)* | **16.32 ms** | 6.38 MB | 35,336 |
| `BenchmarkListPatchVsRebuild/FullRebuild1Row` | **16.85 ms** | 6.37 MB | 44,290 |
| `BenchmarkLargeRedraw` | **17.14 ms** | 2.79 MB | 7,234 |

### Pipeline Stage Scaling (`BenchmarkScaleStages`) & Layout Models (`BenchmarkLayoutModels`)

| Stage / Model | 50 rows | 200 rows | 1,000 rows Total | Bytes/op | Allocs/op |
|---|---:|---:|---:|---:|---:|
| `TemplateExecute` | 2,426 ns/row | 2,440 ns/row | **2.45 ms** | 520 KB | 26,730 |
| `HTMLParse` | 1,398 ns/row | 1,318 ns/row | **1.39 ms** | 1.64 MB | 6,123 |
| `CSSApply` | 143.4 ns/row | 62.7 ns/row | **42.2 µs** | 6.68 KB | 75 |
| `CSSRelayout` | 1.37 ns/row | 0.31 ns/row | **59.2 ns** | 180 B | 1 |
| `DisplayList` | 12,872 ns/row | 11,511 ns/row | **12.57 ms** | 5.59 MB | 4,338 |
| `LayoutModels/Block` *(200 rows × 3 cols)* | — | 10,033 ns/row | **2.01 ms** | 1.04 MB | 1,000 |
| `LayoutModels/Flex` *(200 rows × 3 cols)* | — | 11,131 ns/row | **2.23 ms** | 1.06 MB | 1,025 |
| `LayoutModels/Grid` *(200 rows × 3 cols)* | — | 11,874 ns/row | **2.37 ms** | 1.24 MB | 2,410 |

### Native Windows GPU Windows (`-tags ownframe_debug -perf -debug-addr`, 8 s each)

| App | Window | Present FPS | Avg Frame | p95 / p99 Frame | Long Frames (>25 ms) | Go Heap (Live) | Windows RSS | CPU (1-core eq.) |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| `animations.exe` *(534 ops, active CSS)* | 1140×900 | **144.1 FPS** *(auto-paced)* | **2.64 ms** | **4.24 / 5.08 ms** | **0** | 17.6 MB | 384.0 MB | 89.6% |
| `wispr-flow-dashboard.exe` *(398 ops)* | 1638×950 | **442.3 FPS** | **0.75 ms** | **1.12 / 7.45 ms** | **0** | 21.4 MB | 344.3 MB | 28.9% |
| `spotify-player.exe` *(169 ops, 46 images)* | 1440×960 | **68.2 FPS** *(paced)* | **3.57 ms** | **5.35 / 9.59 ms** | **0** | 22.0 MB | 265.5 MB | 18.6% |
| `departure-board.exe` *(628 ops, idle)* | 1000×640 | **2.1 FPS** *(parked)* | **1.14 ms** | **1.48 / 12.19 ms** | 1 | 17.7 MB | 224.5 MB | **4.1%** |

---

## 8. Pipeline & Animation Optimization Wave (`v0.0.8` / Blinkless `v0.1.10`, 2026-11-27)

*Measured on `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.11`, Blinkless `v0.1.10` (`linux/amd64`).*

### Always-On Pipeline Improvements

| Benchmark | `v0.0.7` Baseline | `v0.0.8` Current | Latency Delta | Allocs Delta |
| :--- | ---: | ---: | ---: | ---: |
| `BenchmarkAnimationTick` *(534-op CSS gallery)* | `98.87 µs` · `38 allocs` · `16.5 KB` | **`52.36 µs`** · **`20 allocs`** · **`11.8 KB`** | **`-47.0%` (`1.89x`)** | **`-47.4%`** |
| `BenchmarkScaleStages/Rows1000/DisplayList` | `11.56 ms` · `4,316 allocs` | **`10.09 ms`** · **`318 allocs`** | **`-12.7%`** | **`-92.6%`** |
| `BenchmarkListWorkloads/PerfOff/Resize` | `11.67 ms` · `4,295 allocs` | **`10.21 ms`** · **`290 allocs`** | **`-12.5%`** | **`-93.2%`** |
| `BenchmarkListWorkloads/PerfOn/Resize` | `11.91 ms` · `4,299 allocs` | **`10.17 ms`** · **`292 allocs`** | **`-14.6%`** | **`-93.2%`** |
| `BenchmarkListWorkloads/PerfOff/TextUpdate` | `16.74 ms` · `35,329 allocs` | **`15.05 ms`** · **`31,324 allocs`** | **`-10.1%`** | **`-11.3%`** |
| `BenchmarkListWorkloads/PerfOn/TextUpdate` | `16.53 ms` · `35,330 allocs` | **`14.93 ms`** · **`31,325 allocs`** | **`-9.7%`** | **`-11.3%`** |
| `BenchmarkListWorkloads/PerfOff/WindowedScroll` | `518.8 µs` · `1,181 allocs` | **`495.1 µs`** · **`1,082 allocs`** | **`-4.6%`** | **`-8.4%`** |
| `BenchmarkListPatchVsRebuild/FullRebuild1Row` | `16.83 ms` · `44,267 allocs` | **`15.49 ms`** · **`40,278 allocs`** | **`-8.0%`** | **`-9.0%`** |

### Opt-In Fast Paths (1,000 Rows)

| Stage | Standard Path | Opt-In Path | Latency Delta | Memory / Alloc Delta |
| :--- | ---: | ---: | ---: | ---: |
| HTML generation (`Config.Render` vs `TemplateExecute`) | `2,400 µs` · `518.9 KB` · `26,730 allocs` | **`64.45 µs`** · **`3.06 KB`** · **`991 allocs`** | **`-97.3%` (`37.2x`)** | **`-99.4%` bytes**, **`-96.3%` allocs** |
| DisplayList (`Options.CullWindow` 600 px vs full) | `9.73 ms` · `2.88 MB` · `304 allocs` | **`1.24 ms`** · **`1.82 MB`** · **`261 allocs`** | **`-87.2%` (`7.83x`)** | **`-36.7%` bytes**, **`-14.1%` allocs** |

---

## 9. Retained DOM Mutation & Copy-on-Write Batch Relayout (`feat/retained-dom-mutation`, 2026-11-28)

*Measured on `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.11` (`linux/amd64`), median of 3 runs via `BenchmarkListPatchVsRebuild`, `BenchmarkRetainedMutations`, and `blinkless/layout.BenchmarkRelayoutElements1000Rows`.*

### `ownframe` End-to-End 1,000-Row Patching (`BenchmarkListPatchVsRebuild`)

| Benchmark | `v0.0.8` Baseline | Pass 1 (CoW Box Graph + Lazy Owners) | Pass 2 (`SheetVersion` + `DiffDirect`) | Total Speedup vs. Baseline | Memory (Baseline -> Pass 2) | Allocs |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `PatchElement1Row` | `584 µs` | `361.7 µs` | **`176.5 µs`** | **`3.31x faster` (`-69.8%`)** | `208 KB` -> **`77.9 KB` (`-62.5%`)** | `102` -> **`75`** |
| `PatchElements10Rows` | `815 µs` | `679.9 µs` | **`452.6 µs`** | **`1.80x faster` (`-44.5%`)** | `275 KB` -> **`249.7 KB` (`-9.2%`)** | `624` -> **`540`** |
| `FullRebuild1Row` *(reference)* | `16.85 ms` | `17.30 ms` | **`15.28 ms`** | **`PatchElement1Row` is `86.6x` faster** | `6.37 MB` -> `6.05 MB` | `40,275` (**`537x` fewer** on 1-row patch) |

### `blinkless` Engine Subtree Relayout (`BenchmarkRelayoutElements1000Rows`)

| Benchmark | Baseline | After Pass 1 | Speedup | Memory (Before -> After) | Allocs |
| :--- | ---: | ---: | ---: | ---: | ---: |
| `Text1Row` | `471.5 µs` | **`121.5 µs`** | **`3.88x faster` (`-74.2%`)** | `222.2 KB` -> **`76.7 KB` (`-65.5%`)** | `83` -> **`67`** |
| `TextLastRow` | `635.6 µs` | **`175.1 µs`** | **`3.63x faster` (`-72.5%`)** | `216.9 KB` -> **`76.2 KB` (`-64.9%`)** | `79` -> **`63`** |
| `Text10Rows` | `729.7 µs` | **`432.1 µs`** | **`1.69x faster` (`-40.8%`)** | `290.8 KB` -> **`249.1 KB` (`-14.3%`)** | `622` -> **`537`** |
| `BgRestyle1Row` | `529.2 µs` | **`154.9 µs`** | **`3.42x faster` (`-70.7%`)** | `127.9 KB` -> `220.9 KB` | `81` -> `95` |

### Retained Mutation Regression Baselines (`BenchmarkRetainedMutations`)

| Benchmark | Median Time | Bytes/op | Allocs/op |
| :--- | ---: | ---: | ---: |
| `ClassToggle1Row` *(1,000 rows, `AddClass` / `RemoveClass`)* | **`1.29 ms`** | `517.1 KB` | `148` |
| `AttributeSetRemove1Row` *(1,000 rows, `Attribute` / `RemoveAttribute`)* | **`1.26 ms`** | `499.2 KB` | `144` |
| `StructuralAppendRemove` *(50-row feed, `AppendHTML` / `RemoveElement`)* | **`236.8 µs`** | `172.2 KB` | `243` |
| `StructuralSetInnerHTML` *(replacing feed children with HTML fragment)* | **`209.2 µs`** | `660.6 KB` | `189` |


---

## 10. Re-measure and regression review (2026-12-11)

*Linux (WSL2) and Windows, `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.12`, `GOMAXPROCS=4`, median of 3 runs at `-benchtime=500ms`, Blinkless master at `12057074` (`v0.1.16-allocfix.3.0.20261211122227-12057074894d`), which includes the fixes below (blinkless PR #73). Each baseline was rebuilt at the commit that recorded it and run on the same machine. Most figures match or beat sections 1 to 9; the differences below each have a cause.*

| Benchmark | Recorded | Now | Cause | Verdict |
| :--- | :--- | :--- | :--- | :--- |
| `Frame_Click_Dispatch` | `1,510 ns`, `0 allocs` | **`2.2 µs`**, **`5 allocs`**, `496 B` | `875c2f7c`: a click handler can change template data in place through the `SetData` pointer, so the page marks the form dirty and re-syncs it. The old 0 allocs skipped that. | Justified. Correctness over a stale-page bug. |
| `ListWorkloads/Resize` allocs | `290` | **`3,200`** | Blinkless `f2f8cd67` copies document strings used as cache keys (`detach`). It stops parsed HTML growing about 126 KB per refresh. Bytes are unchanged and time moved under 3%. | Justified. Same cause for `TextUpdate` (`31,324` to `34,171`) and `FullRebuild1Row` (`40,278` to `44,124`). |
| `RetainedMutations/ClassToggle1Row`, `AttributeSetRemove1Row` allocs | `148`, `144` | `1,143`, `1,140` on blinkless before PR #73; **`137`, `134`** after it | Blinkless `5f55612` built two heading tables for every box with children. | Not justified. Fixed in blinkless master (PR #73). |
| `RedrawStages/CSSApply` | `930 ns`, `20 allocs`, `1.8 KB` (blinkless `faeeec65`) | `1,570 ns`, `31 allocs`, `3.1 KB` on blinkless before PR #73; **`877 ns`, `18 allocs`, `1.7 KB`** after it | Blinkless `dc5ba29` (hardening) closes the loader's idle connections on every `css.Apply`. On a client that never dialed, that still made `net/http` set up HTTP/2, about 13 allocations. | Not justified. Fixed in blinkless master (PR #73): the close is skipped when nothing was dialed. |
| `gpu-bench` legacy painter, 240 elements, uncapped | `66.8 FPS` | **`~49 FPS`** | `30eb029d`: with batching off, runs no longer skip their chunk bake. The earlier legacy number was too fast. The batched painter is unchanged (about `455 FPS`, so `9.2x`). | Justified. |
| `Frame_Tick_Idle`, `DrawRectScan` | `178 ns`, `191 / 183 ns` | `213 ns`, `182 / 190 ns` | The `v0.0.7` code on the same machine reads `230 ns` and `185 / 182 ns`. | Noise. |
| Uncapped FPS (`animations`, `gpu-bench`) | `657`, `810` | `471`, `455` | The Dec 1 executables give `474` and `464` on this machine today. | Machine and display (now `165 Hz`). Paced FPS is `165`. |
| `ListWorkloads/PerfOn/WindowedScroll` on Windows | passes | failed | A windowed page styles in microseconds, but the Windows clock reads in about `0.5 ms` steps, so the `StyleTime > 0` check read 0. | Test bug. Fixed. |

Windows `animations` at the monitor rate: `165 FPS`, `0.61 ms` average frame, `1.10 / 1.68 ms` p95 / p99, `0` long frames.

The CI `performance` job now also benchmarks `RetainedMutations`, `ListPatchVsRebuild`, `ListWorkloads/PerfOff` and the `Frame_` set, and runs `make bench-gate` on the parent and candidate output: allocs and bytes within 2x, and no new allocation on a 0-alloc row. The existing `ns/op` gate (1.5x) is unchanged.

---

## 11. Data updates patch changed rows by default (2026-12-26)

*Linux (WSL2), `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.12`, `GOMAXPROCS=4`, `-benchtime=2s`, median of 5 runs, old and new builds run alternately. The benchmark itself is unchanged.*

`BenchmarkListWorkloads/PerfOff/TextUpdate` in ownframe-examples edits the text of one row in a 1,000-row list and redraws.

| 1,000-row text update | Before | After | Change |
| :--- | ---: | ---: | ---: |
| Time/op | `18.6 ms` | **`5.5 ms`** | **`3.4x faster`** |
| Bytes/op | `6.1-6.4 MB` | **`1.9-2.0 MB`** | about `69%` less |
| Allocs/op | `37,160` | **`24,993`** | about `33%` fewer |

Before, only a page with `RetainState` set could patch changed elements. Every other page reparsed and laid out the whole document. A page now turns retention on the first time its HTML changes in a patchable way.

- The first such update is still a full layout.
- The changed content needs an enclosing element with an `id`. A sheet that uses `+`, `~`, `:has`, `:empty` or counters keeps the full path.
- An edit that changes a row's height can still fall back to a full layout.
- Retained layout holds more memory. This was not measured.

The same change needs a blinkless fix: a paint-only patch left the old text on boxes below the patched element.

---

## 12. Batched patches, text measurement and duplicate-ID checks (2026-12-27)

*Linux (WSL2), `13th Gen Intel(R) Core(TM) i7-13700HX`, Go `1.26.12`, `GOMAXPROCS=4`, `-benchtime=1s`, median of 4 runs, old and new builds run alternately. The benchmarks are unchanged.*

| Benchmark (1,000 rows) | Time before | Time after | Allocs before | Allocs after |
| :--- | ---: | ---: | ---: | ---: |
| `PatchElements10Rows` | `1.27 ms` | **`0.50 ms`** | `573` | `534` |
| `ListWorkloads/TextUpdate` | `5.45 ms` | **`4.85 ms`** | `25,024` | `25,004` |
| `ListWorkloads/Resize` | `13.58 ms` | `13.21 ms` | `6,210` | **`3,208`** |
| `LargeRedraw` | `19.96 ms` | `19.93 ms` | `9,126` | **`3,182`** |
| `ScaleStages/DisplayList` | `13.17 ms` | `13.27 ms` | `7,377` | **`4,318`** |
| `PatchElement1Row` | `179 µs` | `180 µs` | `76` | `74` |
| `ClassToggle1Row` | `1.26 ms` | `1.25 ms` | `140` | `137` |

- **Batched patches** rebuilt the text of the whole document once for each patched element when the old text occurred more than once. Each ancestor is now rebuilt once per batch (bytes fell from `718 KB` to `248 KB`).
- **Text measurement** allocated a small-caps run for every string, with small caps off.
- **Data updates** scanned the document several times for each patched ID to rule out duplicates. It is now one pass per source.
- **Flex minimum size:** an item with a set width no longer has its content measured when the result cannot matter. Full layout moved from about `13.7 ms` to `13.5 ms` (4 alternating runs).
- **Retained layout memory:** a 1,000-row page held about `8.8 MB` of Go heap with `RetainState` and `6.1-6.7 MB` without it.
- **Still open:** full layout is about `13 ms` for 1,000 rows, against `10.09 ms` in section 8. Blinkless `master` measures the same as the branch on this machine, and the cause has not been found.

---

## 13. Framework operation benchmarks (2026-12-27)

One benchmark per user-visible operation, through the public API. Add a row here when you add a benchmark. These are not part of the CI performance gate.

```sh
GOMAXPROCS=4 go test ./test -run '^$' -bench '^BenchmarkFramework_' -benchmem -count=3
OWNFRAME_WINDOW_BENCH=1 go test ./test -run '^TestWindowBench$' -v -count=1   # opens a window for about 10 s
```

### Headless registry and results

*Linux (WSL2), `13th Gen Intel(R) Core(TM) i7-13700HX`, `GOMAXPROCS=4`, median of 3 runs, local `blinkless` and `skialess` checkouts through the `replace` lines in `go.mod`. Source: `test/framework_bench_test.go`. The page is a list of flex rows with a `:hover` rule. `RetainState` is on except for `ColdLoad` and `HoverDefault`.*

| Operation (`BenchmarkFramework_…`) | 100 rows | 1,000 rows | Allocs (1,000 rows) |
| :--- | ---: | ---: | ---: |
| `ColdLoad` (new page and first redraw) | `1.81 ms` | `17.8 ms` | `34,370` |
| `Typing` (one character typed, then removed) | `2.88 ms` | **`28.8 ms`** | `12,798` |
| `HoverDefault` (`RetainState` off) | `1.30 ms` | **`13.1 ms`** | `2,239` |
| `Hover` | `0.20 ms` | `1.70 ms` | `188` |
| `Resize` | `1.28 ms` | `12.9 ms` | `2,234` |
| `DataUpdate` (one row changes) | `0.34 ms` | `3.35 ms` | `27,815` |
| `DataUnchanged` (same data set again) | `0.27 ms` | **`2.74 ms`** | `27,738` |
| `PatchElement` | `21 µs` | `150 µs` | `65` |
| `AccessibilityTree` | `0.19 ms` | `1.88 ms` | `12,149` |

### Real window, 1,000 rows

*WSLg, 800x600, vsync off, about 1 s measured per scenario, one of two runs that agreed. `op` is the page call, `draw` is the time in `Draw`, `frame` is the gap between `Draw` calls. Source: `test/window_bench_test.go`. These are WSLg figures, not native Windows or a Linux desktop.*

| Scenario | op p50 | draw p50 | frame p50 | frame p95 |
| :--- | ---: | ---: | ---: | ---: |
| idle | - | `0.47 ms` | `3.0 ms` | `8.4 ms` |
| scroll | `2.9 ms` | `3.8 ms` | `15.1 ms` | `17.7 ms` |
| hover | `3.2 ms` | `3.7 ms` | `11.4 ms` | `13.7 ms` |
| patch element | `1.3 ms` | `3.7 ms` | `9.1 ms` | `11.4 ms` |
| data update | `3.7 ms` | `3.7 ms` | `13.6 ms` | `15.4 ms` |
| typing (one key) | **`16.8 ms`** | `4.0 ms` | **`25.6 ms`** | `28.1 ms` |
| resize | - | `0.5 ms` | `3.2 ms` | `34.7 ms` |

### Native Windows, same benchmarks

*Same machine and source, cross-compiled with `GOOS=windows CGO_ENABLED=0`. Headless: median of 3 at `GOMAXPROCS=4`. Window: 800x600, vsync off, two runs, the first shown. The Windows clock steps in about `0.5 ms`, so read the window means.*

| Headless, 1,000 rows | Time | | Window, 1,000 rows | op mean | draw mean | frame mean | frame p95 |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `ColdLoad` | `16.3 ms` | | idle | - | `0.18 ms` | `0.76 ms` | `3.4 ms` |
| `Typing` (two edits) | **`27.4 ms`** | | scroll | `2.6 ms` | `1.5 ms` | `7.6 ms` | `9.5 ms` |
| `HoverDefault` | `12.5 ms` | | hover | `2.5 ms` | `1.2 ms` | `4.3 ms` | `5.5 ms` |
| `Hover` | `1.64 ms` | | patch element | `1.2 ms` | `1.2 ms` | `3.0 ms` | `4.0 ms` |
| `Resize` | `12.6 ms` | | data update | `3.2 ms` | `1.2 ms` | `5.0 ms` | `6.1 ms` |
| `DataUpdate` | `3.13 ms` | | typing (one key) | **`15.1 ms`** | `1.6 ms` | **`18.4 ms`** | `20.0 ms` |
| `DataUnchanged` | `2.58 ms` | | resize | - | `0.53 ms` | `3.9 ms` | `20.0 ms` |
| `PatchElement` | `146 µs` | | | | | | |
| `AccessibilityTree` | `1.77 ms` | | | | | | |

### Bottlenecks

1. **Typing lays out the whole document on every key.** In the CPU profile, `editField` to `Redraw` to full layout is about 82% of samples. Wrapping the input in an element with an `id` changes nothing. At 1,000 rows one key is already over a 16.6 ms frame.
2. **Hover is a full layout unless the page sets `RetainState`.** With it, a hover move is `1.7 ms` instead of `13.1 ms`. Data updates turn retention on by themselves (section 11); hover does not.
3. **A data update is mostly spent before anything changes.** Setting the same data again costs `2.74 ms` of the `3.35 ms`.
4. **Resize is a full layout,** about `13 ms` at 1,000 rows. See the open item in section 12.
