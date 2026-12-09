# Spring motion

`ownframe.Springs` animates an element with spring physics. A spring keeps its
position and velocity when the target changes, so a drawer that is half open
when the user closes it turns around smoothly. A CSS `transition` restarts from
the current value with no velocity, and a CSS timing function cannot carry
velocity across a retarget.

Springs write retained paint only: a baked transform and an alpha on the
element's display operations, the same operations [frames.md](frames.md)
patches. They never lay the page out again and never call `Redraw`.

```go
springs := ownframe.NewSprings(page, ownframe.SpringFromDuration(450*time.Millisecond, 0.25))
page.SetTick(springs.Tick(nil))

springs.Jump("drawer", ownframe.SpringX, 210)   // start hidden, no motion
springs.Target("drawer", ownframe.SpringX, 0)   // slide in
springs.Target("drawer", ownframe.SpringX, 210) // turn around mid-flight
springs.ScaleTo("sheet", 1)
springs.FadeTo("sheet", 1)
```

The [springs example](../examples/springs) shows a toggle, a drawer, a bottom
sheet, and two balls that retarget with different physics.

## Properties

| Property | Unit | Rest value |
| --- | --- | --- |
| `SpringX`, `SpringY` | CSS pixels from the laid-out place | 0 |
| `SpringScale` | factor, about the center of the element's painted box | 1 |
| `SpringOpacity` | factor on the element's own alpha | 1 |

The properties of one element compose into one transform per operation, so
moving and scaling the same element do not overwrite each other. A baked
transform the operation already carries stays, and the spring pose applies
outside it. Opacity multiplies each operation's own alpha. An element made of
several overlapping operations is faded operation by operation, not as one
group, so overlapping translucent parts show through each other. Zero opacity
draws at an alpha just above zero, because the engine reads exactly zero as
unset.

## What stays where layout put it

Hit-test boxes (`Page.Boxes`), accessibility geometry and the template do not
move with a spring. Hit testing still sees the element at its laid-out place,
so lay the page out at the resting place and spring the offset, and keep a
hidden element away from controls: a drawer parked off screen by a spring still
has its box where layout placed it. The example's template places its drawer
and sheet where no button sits, and a test fails if that changes.

## Frames and idle

Springs request a frame only while one is moving. `Tick` steps them from the
page tick; `page.SetTick(springs.Tick(next))` runs `next` afterwards. Once every
spring has settled, `Step` does nothing, makes no damage, and asks for no frame.
A registered tick still gives the desktop window its 125 ms compatibility wake
when the page is idle ([frames.md](frames.md)); that wake runs a tick that does
nothing.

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
| `OnSettled(fn)` | `fn(id)` runs when every spring of an element has come to rest. |
| `Value`, `Velocity`, `Active`, `Tracked`, `Stats` | Read state and counters. `Stats().Relayouts` is 0 by construction. |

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
pixels and 0.5 pixels per second for `SpringX` and `SpringY`, 0.001 and 0.01 for
scale and opacity. A spring with zero damping never settles.

## Limits

- A page that fell back to the bitmap path has no display list. `Target`
  reports false and nothing moves.
- Do not spring a property that a CSS animation or transition also writes. The
  two overwrite each other every frame. Turn the automatic driver off with
  `Page.Window().SetAnimations(false)` first.
- Color, border radius and layout-affecting size are not springs. Animating a
  size means a relayout per frame, which this API does not do.
- A spring that overshoots scale or opacity past the range the engine accepts is
  clamped for opacity, not for scale.
- The tests run the real page headless and the example was checked through
  `-web`. It was not run on Windows or macOS, on real GPU hardware, or with
  retained layer promotion under a spring.

## Cost

Measured on a WSL2 development machine, CPU only, with no rendering:

| Benchmark | Time per step | Allocations |
| --- | --- | --- |
| `BenchmarkSpringStep` (`internal/motion`, one spring) | about 32 ns | 0 |
| `BenchmarkSpringSetStep` (`internal/frame`, an element of two operations with two springs, including damage boxes) | about 550 ns | 0 |

These are the cost of advancing and writing the pose, not of drawing it. No
frame-latency percentile, memory or window CPU figure has been measured for
springs, and none has been compared with a CSS keyframe example.
