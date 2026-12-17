# Spring motion

`ownframe.Springs` animates an element with spring physics. A spring keeps its
position and velocity when the target changes, so a drawer that is half open
when the user closes it turns around smoothly. A CSS `transition` restarts from
the current value with no velocity, and a CSS timing function cannot carry
velocity across a retarget.

Every property but one writes retained paint only: a baked transform, an alpha
or a color on the element's display operations, the same operations
[frames.md](frames.md) patches. They never lay the page out again and never call
`Redraw`. The exceptions, `SpringWidth`, `SpringHeight` and the margin and
padding sides, are layout: they ask the page to lay one element out again each
frame they move. See [Width and height](#width-and-height) and
[Margin and padding](#margin-and-padding).

```go
springs := ownframe.NewSprings(page, ownframe.SpringFromDuration(450*time.Millisecond, 0.25))

springs.Jump("drawer", ownframe.SpringX, 210)   // start hidden, no motion
springs.Target("drawer", ownframe.SpringX, 0)   // slide in
springs.Target("drawer", ownframe.SpringX, 210) // turn around mid-flight
springs.ScaleTo("sheet", 1)
springs.FadeTo("sheet", 1)
springs.SkewTo("tag", 12, 0)                       // lean 12 degrees
springs.BackgroundTo("chip", color.RGBA{R: 245, G: 158, B: 11, A: 255})
```

The [springs example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/springs) shows a toggle, a drawer, a bottom
sheet, two balls that retarget with different physics, and a lane for each of
translate (a diagonal move in a taller lane), rotation, scale and opacity plus one
element that moves, turns, scales and fades at once, then width, height, skew and color.
Four narrower lanes at the right of the All together, Width, Height and Color
rows show the springs that need the engine's box spacing, one relayout for several
elements, or a gradient on text: Siblings (two sprung bars in one container),
Margin, Padding and Gradient (text painted with `fill-image`, mixed toward pink).
Click a lane, then click it again while it is moving. Below a
horizontal rule the same properties repeat with plain CSS `@keyframes` (skew
as `skewX`, the same 35 degrees as the spring lane, and a `cubic-bezier` overshoot
lane to set beside the Bouncy ball), plus
color (as keyframes and as a CSS `transition`) and width, so the two can be
compared: a
keyframe animation clicked mid-flight restarts from the other end and drops the
speed, where a spring keeps it. The keyframe lanes need the desktop window; `-web`
does not tick, so it shows their committed frame without motion.

For a picture or frame-rate run with no input, `-move` starts the two balls and
`-play lean,tint` starts the named showcase lanes (`slide`, `spin`, `pop`, `fade`,
`combo`, `width`, `height`, `lean`, `tint`, `margin`, `padding`, `siblings`,
`gradient`) as if each had been clicked once. With
`-tags ownframe_debug` and `-debug-addr`, `/debug/frame.png` and `/debug/state`
then show the motion and the relayout counts from a script.

## Properties

| Property | Unit | Rest value |
| --- | --- | --- |
| `SpringX`, `SpringY` | CSS pixels from the laid-out place | 0 |
| `SpringScale` | factor, about the center of the element's painted box | 1 |
| `SpringOpacity` | factor on the element's own alpha | 1 |
| `SpringRotate` | degrees clockwise, about the center of the element's painted box | 0 |
| `SpringWidth`, `SpringHeight` | CSS pixels added to the laid-out border-box width or height; layout, not paint (see [Width and height](#width-and-height)) | 0 |
| `SpringMarginTop`, `SpringMarginRight`, `SpringMarginBottom`, `SpringMarginLeft` | CSS pixels added to one side of the laid-out margin; may go negative; layout, not paint (see [Margin and padding](#margin-and-padding)) | 0 |
| `SpringPaddingTop`, `SpringPaddingRight`, `SpringPaddingBottom`, `SpringPaddingLeft` | CSS pixels added to one side of the laid-out padding, floored at zero; layout, not paint | 0 |
| `SpringSkewX`, `SpringSkewY` | degrees of shear, about the center of the element's painted box; clamped to 89 | 0 |
| `SpringBackground`, `SpringColor`, `SpringBorder` | color mix from the declared color (0) toward a tint (1); see [Colors](#colors) | 0 |

The properties of one element compose into one transform per operation, so
moving, turning and scaling the same element do not overwrite each other. The
order is translate, then rotate, scale and skew about the painted center. A baked
transform the operation already carries stays, and the spring pose applies
outside it. Opacity multiplies each operation's own alpha. An element made of
several overlapping operations is faded operation by operation, not as one
group, so overlapping translucent parts show through each other. Zero opacity
draws at an alpha just above zero, because the engine reads exactly zero as
unset.

## What stays where layout put it

Hit-test boxes (`Page.Boxes`), accessibility geometry and the template do not
move with a paint spring. A layout spring (width, height, margin, padding) is the
exception: it changes layout, so the boxes follow it. Hit testing still sees the element at its laid-out place,
so lay the page out at the resting place and spring the offset, and keep a
hidden element away from controls: a drawer parked off screen by a spring still
has its box where layout placed it. The example's template places its drawer
and sheet where no button sits, and a test fails if that changes.

## Frames and idle

`NewSprings` steps itself every frame through a page tick hook, so there is no
tick to register and `Page.SetTick` stays free for the app. The hook does not
make the page poll. A page whose only per-frame work is a spring hook asks the
window for a frame only while a spring moves, and parks like a static page once
every spring has settled: no damage, no frame request, no 125 ms compatibility
wake. (`SetTick` does keep that wake alive, which is why springs do not use it.)
`Close` detaches the hook.

`Step(now)` takes a clock of your own. One step integrates at most 100 ms, so a
window that was hidden or paused for a minute resumes where it was instead of
jumping to the end.

## Redraw, resize and release

A `Redraw` or a resize that builds a new display list returns every element to
its laid-out place. The springs notice the new list on the next tick, find each
element again by id, and write the current pose back, so a drawer that is open
stays open. An element whose id no longer paints anything is released.

A spring that settles at its rest value releases its element and holds no
state. An element parked away from rest stays held so it can be restored after
a redraw. `Cancel(id)` releases an element at once; it stays in its current pose
until the next redraw.

## Control

| Call | Effect |
| --- | --- |
| `Jump(id, prop, value)` | Place a property with no motion. Use it for a hidden start pose. |
| `Configure(id, cfg)` | Change one element's physics. Position and velocity carry over. |
| `SetReducedMotion(true)` | Targets land at once and springs in flight settle at their targets. No frames are requested. |
| `SetPaused(true)` | Stop stepping. Resuming continues from the same velocity and does not play back the pause. |
| `Close()` | Detach from the page tick. Elements stay in their pose until the next redraw. |
| `OnSettled(fn)` | `fn(id)` runs when every spring of an element has come to rest. |
| `Value`, `Velocity`, `Active`, `Tracked`, `Stats` | Read state and counters. `Stats().Relayouts` is 0 unless a layout spring (`SpringWidth`, `SpringHeight`, `SpringMargin*`, or `SpringPadding*`) is used. |
| `Err()` | The last error the engine returned for a width relayout, or nil. |

The library has no operating system reduced-motion switch to read. The app
decides and calls `SetReducedMotion`, as the example's button does.

## Physics

`SpringConfig` takes `Stiffness`, `Damping` and `Mass`. `SpringFromDuration`
builds one from a duration and a bounce: bounce 0 is critically damped with no
overshoot, positive values overshoot, and negative values creep in. Each step is
the exact closed-form solution of the damped oscillator, so the result does not
depend on frame rate or on how a span of time is divided into steps. The
integrator checks itself against a numerical solution in `internal/motion`'s
tests.

A zero `RestDelta` or `RestSpeed` picks a band that suits the property: 0.05 CSS
pixels (or degrees) and 0.5 per second for `SpringX`, `SpringY`, `SpringRotate`,
`SpringSkewX`, `SpringSkewY`, `SpringWidth`, `SpringHeight`, `SpringMargin*`,
and `SpringPadding*`; 0.001 and 0.01 for `SpringScale`, `SpringOpacity`,
`SpringBackground`, `SpringColor`, and `SpringBorder`. A spring with zero damping
never settles.

## Limits

- A page that fell back to the bitmap path has no display list. `Target`
  reports false and nothing moves.
- Do not spring a property that a CSS animation or transition also writes. The
  two overwrite each other every frame. Turn the automatic driver off with
  `Page.Window().SetAnimations(false)` first.
- Border radius and every other CSS property not listed in "Properties" are not
  springs. See "Other properties" below. Width, height, margin and padding are
  the layout channels; their limits are in [Width and height](#width-and-height)
  and [Margin and padding](#margin-and-padding).
- Overshoot past 1 is clamped for opacity, not for scale.
- Gradient and image text is recolored by a cross-fade toward the tint, not by
  rewriting gradient stops, so a mid-spring frame is the gradient washed toward
  the tint. Only the glyph fill is mixed: the `-webkit-text-stroke` outline
  image (`stroke-image`) keeps its paint, and `BorderColorTo` does not reach it.
  A tinted run skips the composed-run cache and paints through the scratch
  images each frame, which costs more than the flat path; the cache serves it
  again at mix 0.
- Gradient and image text needs `Op.SetTextFillTint` and `Op.TextFillTint` from
  blinkless (included in the pin in `go.mod`).
- Not checked: macOS, Linux on a real GPU, retained layer promotion under a
  spring, and a sprung element inside a clipping container. Windows was checked
  for frame rate only (see Cost).

## Width and height

`SpringWidth` and `SpringHeight` set the element's real size, so siblings reflow
around it and text keeps its shape, which a paint-only stretch could not do. They
use the engine's override relayout, the path a CSS `width` or `height`
transition takes ([css-motion.md](css-motion.md)), with every sprung element sent
in one call. The value is a delta in CSS
pixels from the laid-out size, floored at zero. It is measured on the border box,
the box `Page.Boxes` reports, so a padded or bordered element does not jump when
the spring starts.

```go
springs.WidthTo("bar", 190)   // 190 px wider than laid out
springs.HeightTo("bar", 40)   // and 40 px taller, in the same relayout
springs.WidthTo("bar", 0)     // back to the declared width
if err := springs.Err(); err != nil { /* the engine refused */ }
```

What it costs and where it stops:

- **A relayout per frame.** While a size moves, each frame lays the moving
  elements out again in one engine pass and the page adopts the new display.
  Every sprung element, whatever its channel, shares that one pass, so
  `Stats().Relayouts` counts frames, not elements (plus one extra frame the
  first time an element with padding or border is measured). Every paint
  property, including skew and color, stays at 0. When nothing moves, nothing is
  relaid out.
- **A held size is sent again every pass.** The engine keeps no override between
  calls, so a relayout that left a settled sprung element out would put it back
  at its declared size. While any layout spring moves, the pass also carries every
  other element whose sprung size the page still holds, in whatever container it
  sits, and the engine places each containing block once. The cost of a frame
  therefore grows with the number of held sizes, not only the moving ones.
  Springs back at rest drop out of the set and are no longer sent.
- **First use owes one redraw.** The relayout needs retained layout state. The
  first layout spring turns it on and the page pays one redraw on that tick, so
  the size starts one frame late.
- **Padding and border cost one more relayout, once.** The engine's override sets
  the CSS size, which a content-box element draws inside its padding and border.
  The first relayout of an element measures the difference and corrects the size
  before the frame is drawn, so the wrong size is never painted. An element with
  no padding or border, or with `box-sizing: border-box`, needs no correction. A
  box the engine makes smaller than asked, from a flex shrink or a `max-width`,
  reads as having none.
- **In-flow elements only.** The engine cannot lay out again an element that
  sits inside an absolute or fixed box ("subtree holds an out-of-flow box"). The
  spring reports that through `Err()`, drops the size, and stops asking for
  frames until the next target. Keep the element and its ancestors in normal
  flow (`position: relative` is fine).
- **Several sprung elements per container hold together.** The set sends every
  sprung size to the engine in one call, and the engine applies them all to the
  cascade before it places the containing block once, so siblings (or an element
  and one nested in it) all keep their size. This needs the engine's
  `layout.RelayoutElementsWithOverrides`. It validates every element and value
  before it builds the first block, so a refusal changes nothing. A failure that
  only the build reveals, such as a size that would resize the container itself
  (`ErrOverrideReflow`), can still come after an earlier block was placed. The
  page then adopts that partly patched display, `Err()` reports the error, and
  every size is sent again at the next target.
- **A size that resizes its own container is refused.** An element in an
  auto-height container whose spring would grow the container escapes the block
  the engine re-places. `Err()` reports it and the size is dropped until the next
  target. Give the container a fixed size on that axis.
- **A redraw puts the declared size back**, and the spring applies the sprung
  size again on the next tick. The delta stays measured from the declared size.
- **Other elements' poses are kept.** A relayout hands back a display whose
  unchanged operations still carry their spring pose. The set keeps each
  element's declared paint instead of reading the pose back as paint, so a
  moved sibling is not moved twice. One relayout per frame.
- **Hit boxes follow the new size**, because layout really changed.
- Do not also drive the same element's `width` or `height` with a CSS animation
  or transition.

## Margin and padding

`SpringMarginTop`, `SpringMarginRight`, `SpringMarginBottom`, `SpringMarginLeft` and
the four `SpringPadding` sides change the element's real spacing, so siblings reflow
and the box moves or grows. They are layout channels: they share the engine's
engine relayout with width and height, so an element that springs width,
height, margin and padding costs **one relayout per frame**, and `Stats().Relayouts`
stays 0 until one of them is used. The value is a delta in CSS pixels from the
laid-out value of that side.

```go
springs.MarginTo("card", 0, 0, 24, 0)     // 24 px more margin below
springs.PaddingTo("card", 8, 8, 8, 8)     // 8 px more padding on every side
springs.Target("card", ownframe.SpringMarginLeft, -12) // one side, negative
```

**Why one channel per side.** A single `SpringMargin` or `SpringPadding` that moves
all four sides together cannot express an accordion that grows only its bottom
padding or a card that slides in on its left margin. Per side matches the CSS
longhands the engine override takes, composes into the uniform case through
`MarginTo` and `PaddingTo` (the four-value order of the CSS shorthand), and costs
no more: the request is one list either way.

**Where the delta starts.** The element's margin and padding are read from the
display, as computed CSS pixels (`Box.Margin` and `Box.Padding` in blinkless, top,
right, bottom, left). They are read when the spring first touches the element and
again after a `Redraw`, which puts the declared values back. The override sent is
the absolute value, declared plus delta, every call, because the engine keeps no
override between calls.

**Margin may be negative.** CSS allows it and the engine honors it: a negative bottom
margin pulls the next sibling back over the element. A spring with overshoot can
therefore carry a margin below zero for a moment. **Padding is floored at zero**,
as CSS requires, so a padding spring that overshoots below zero rests at zero for
that frame.

**Padding and the size springs.** Padding changes the border box of a content-box
element and not that of a border-box one, and width and height springs are measured
on the border box. The set keeps both promises:

- With no width or height spring on that axis, a padding spring does what CSS does.
  A content-box element grows by the padding; a `box-sizing: border-box` element keeps
  its size and the content shrinks.
- With a width spring (for left and right padding) or a height spring (for top and
  bottom) on the same element, the border box stays at the sprung size on every
  frame and the content absorbs the padding. The set measures the padding and border
  once, predicts them as the padding moves, and sends the CSS size that keeps the
  border box where the spring says. Whether padding moves the box (content-box) or not
  (border-box) is learned from the first measurement or the first padding move.
  When that guess is wrong, the first frame or two that move the padding cost a
  second relayout before they are drawn; after that it is one per frame.

What it costs and where it stops:

- **The engine change.** Reading margin and padding needs `layout.Box.Margin` and
  `layout.Box.Padding` from blinkless (included in the pin in `go.mod`).
- **Auto margins read as 0.** The box position carries what `auto` resolved to,
  but the margin has no length to build on, so a spring on an `auto` side replaces
  the `auto` with a length: a block centered with `margin: 0 auto` jumps to the
  left edge when its left margin springs. Spring a centered element with
  `SpringX`.
- **A collapsed top margin reads as 0.** The first child of a block whose margin
  collapses through its parent has that margin drawn on the parent, and the engine
  reports 0 on the child. A spring on that side builds on 0. Put the element in a flex
  or grid container, or give its parent padding or a border, to spring it.
- **Relative lengths are sent as pixels.** `em` spacing is read as the pixels it
  resolved to and the override sends pixels, so the element stops following its
  font size while a spring holds it. The engine resolves a percentage margin or
  padding against the viewport width, not the container, and the spring builds on
  that number.
- **The same limits as width and height** apply: in-flow elements only,
  several sprung elements per container hold together through `layout.RelayoutElementsWithOverrides`
  (a size that resizes its own container is still reported through `Err()`), first use owes one redraw, and
  a redraw puts the declared spacing back and the spring applies the sprung value
  again.
- **Do not also drive the same properties with a CSS animation or transition.**

## Colors

`BackgroundTo`, `TextColorTo` and `BorderColorTo` take a `color.Color` and spring
a mix between the element's declared color and that tint, so the property is one
number from 0 to 1 per family, and a retarget keeps its velocity like any other.
`RestoreColors` springs every family back to the declared colors. `Target` on
`SpringBackground`, `SpringColor` or `SpringBorder` moves the mix without
changing the tint.

```go
springs.BackgroundTo("chip", amber)
springs.TextColorTo("chip", ink)
springs.BorderColorTo("chip", brown)
springs.RestoreColors("chip")
```

- Each family recolors only the operations the element itself paints, the same
  sets a CSS color transition writes: fills, text runs, and borders and
  outlines. A child's fill, a parent's text and other elements do not change.
  An element with no operation of that family, such as text color on an element
  with no text, reports false and changes nothing.
- Only red, green and blue mix. The alpha of the tint is ignored, and each
  operation keeps its own alpha.
- A spring that overshoots 1 or undershoots 0 flashes past the tint, and each
  component is clamped to 0..1.
- Retargeting to the same tint bends the motion. Retargeting to a different
  tint while the mix is away from 0 does not jump: the old tint blends into the
  new one with a second, hidden spring of the same physics, while the mix keeps
  its position and velocity. A retarget in the middle of that blend starts from
  the tint in force. With the mix at 0 the tint is not visible, so it changes
  at once. Reduced motion snaps both.
- Text painted with a gradient or an image (`fill-image`) mixes too, with a
  different mechanism. The engine hands the display list that paint as an
  already rendered image attached to the text run, with no gradient stops to
  mix, so the spring does not touch the image. It writes the mix and the tint
  color on the run (`SetTextFillTint`), and the painter mixes the image toward
  that color as it draws, on the screen path and on the software path. At mix 0
  the run paints its gradient as laid out, and at mix 1 every glyph pixel is the
  tint, each keeping the image's own alpha. The mix is a plain cross-fade of the
  painted pixel and the tint, so the middle of a spring is a blend of the
  gradient and the tint, not a recolored gradient. The flat color of the run
  mixes as well, and a text run with no gradient is unchanged. This needs a
  blinkless that carries `SetTextFillTint`; see Limits above.
- A redraw puts the declared colors back and the next tick applies the mix
  again, the same rule as the paint properties.
- Colors cost the same as a paint spring: no relayout, one damage box per step.

## Other properties

A spring can drive any property that boils down to a number written onto
retained paint. Ten do today: the two translations, scale, opacity, rotation,
two skews and the three color mixes. Width, height, and the four sides of margin and of padding go through a relayout instead. CSS has far more properties than that, and they fall into groups with
different answers:

| Group | Examples | Spring? |
| --- | --- | --- |
| Paint numbers on retained ops | the channels above | Yes, one channel each, cheap |
| Colors | `background-color`, `color`, border colors | Yes: `SpringBackground`, `SpringColor`, `SpringBorder` (see [Colors](#colors)) |
| Layout | `width`, `height` | Yes, `SpringWidth` and `SpringHeight`, at the cost of one relayout per frame, shared by every sprung element (see [Width and height](#width-and-height)) |
| Layout | `margin`, `padding` | Yes, one channel per side (see [Margin and padding](#margin-and-padding)), in the same relayout |
| Layout | `top`, `left`, `font-size` | Same mechanism, so possible; not built |
| Discrete or non-numeric | `display`, `position`, `visibility`, `z-index` | Never: there is nothing to interpolate |
| Engine-deferred | `filter`, `clip-path`, shadows, radii | No: the engine cannot repaint them from retained ops yet |

Most of the long CSS property list is not animatable at all, so the work is a
short list of channels, not one spring per property. Anything outside this
table is not promised, the same rule [css-motion.md](css-motion.md) states for
its own property set. For other properties today, use a CSS `transition` or
`@keyframes`, which run through `internal/motion`.

## Cost

Per-step CPU, measured with no rendering:

| Benchmark | Time per step | Allocations |
| --- | --- | --- |
| `BenchmarkSpringStep` (`internal/motion`, one spring) | about 32 ns | 0 |
| `BenchmarkSpringSetStep` (`internal/frame`, an element of two operations with two springs, including damage boxes) | about 550 ns | 0 |

Live window, measured on 2026-12-10 on WSL2 under WSLg (Xwayland, software
rendering, a 2560 x 1600 monitor that reports 59.99 Hz). The
[springs example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/springs) ran built with `-tags ownframe_debug` and
`-perf`, as a 1920 x 1080 page on that monitor. One xdotool click sent two balls
on a spring trip that moved for about 5 seconds. Present counts, frame
percentiles and RSS come from `/debug/state`, CPU from `/proc`. Moving rows are
the steady seconds after the first.

| `MaxFPS` | Presents per second while moving | CPU of one core | Frame p95 / p99 (ms) | RSS (MB) |
| --- | --- | --- | --- | --- |
| 60 | **44-48** | 78-84% | 11-14 / 16.4 | 182-184 |
| 120 | **44-47** | 88-90% | 15-20 / 17-19 | 182-184 |
| 144 | **44-49** | 89-98% | 17-22 / 19-21 | 182-185 |

- The cap did not change the rate. Every setting settled at about 45 presents a
  second with a core near saturation, so this machine cannot reach 60, 120 or
  144 at 1920 x 1080, and these runs do not show a cap being met. They show the
  loop stays on the active path and does not exceed the cap.
- The CSS keyframe example (`ownframe-examples/animations`) at the same size and a 60
  cap ran at 40-47 presents a second with 90-106% CPU, p95 11-18 ms, p99
  16-25 ms and 213-221 MB RSS. Its content differs, so this is a ceiling check
  and not a comparison: the limit here is the renderer, not springs.
- After the springs settled the window went idle: about 0.2 presents a second
  and 1-4.5% CPU, the same 2-3% it used before the click. Relayouts stayed 0.
  The one extra redraw in the run is the click handler's own.

### Windows

Measured on 2026-12-10 on the same machine's Windows side, with a Windows
build of the same example (`-tags ownframe_debug`, `-perf`). The window sat on
the 2560 x 1600 panel, which reports 165 Hz and runs at 150% scaling, with a
1280 x 720 page: 1920 x 1080 pixels. The example started its own trip (`-move`),
so no input was involved, and a near-undamped spring kept it moving for the
whole 12-16 second run. Which GPU Windows used for the panel was not checked.

| `MaxFPS` | Presents per second while moving | CPU of one core | Frame p95 / p99 (ms) | RSS (MB) |
| --- | --- | --- | --- | --- |
| 60 | **59.8-60.1** | 14-22% | 0.8-1.1 / 1.1-2.0 | 156-165 |
| 120 | **119.8-120.2** | 22-42% | 0.6-1.3 / 1.1-1.8 | 158-168 |
| 144 | **143.9-144.1** | 35-81% | 1.1-1.8 / 1.1-1.9 | 159-168 |
| 165 | **159-165** | 38-72% | 0.7-1.6 / 1.1-2.1 | 157-167 |
| 0 (default) | **160-165** (reports 165) | 44-84% | 0.9-1.6 / 1.2-2.2 | 160-168 |
| -1 (uncapped) | **169-259** | 44-76% | 1.1-1.5 / 1.2-1.8 | 159-169 |

- Windows meets every cap that the panel's refresh rate allows, 3 to 4 times
  the 45 presents a second the same build reaches under WSLg, and the default
  paces to the panel at 165.
- Relayouts stayed 0. CPU is the CPU time of the app process alone, as a share
  of one core (all its threads, so it can pass 100%). It leaves out GPU time,
  the Windows compositor and other processes, and includes the app answering
  one `/debug/state` request a second. It varies a lot from second to second.
- Idle on Windows is zero once the machine is quiet. A first run, made while
  the machine was busy with other work, showed bursts of 3-16 presents a second
  in an idle window, including a `hello` window with no springs. Repeated on an
  idle machine, the springs window presented 0 times in 12 seconds, both when
  no spring ever started and 20 seconds after a trip (about 2% CPU), and
  `hello` was the same. Frame-rate runs on the idle machine gave 60.0, 120.1,
  144.0 and 164.8 presents a second at caps 60, 120, 144 and 165, 164.8 at the
  default, and 200-370 uncapped.
