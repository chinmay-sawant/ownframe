## OwnFrame v0.0.18

Screens can keep Tab and Escape for themselves, idle pages use less work, and several input, hit-testing and text-size bugs are fixed.

- **Compare:** https://github.com/chinmay-sawant/ownframe/compare/v0.0.17...v0.0.18
- **Engine pins:** `blinkless` at `39b5457` (the `v0.2.3` commit), `skialess` and `skialess/ebiten` at `85f6379` (root `v0.2.1` commit), Go `1.26.12`

### New
- A screen can claim a Tab or Escape press with the `ClaimKey` handler, so an editor can indent with Tab and see which field Escape came from.

### Fixes
- A lone character typed in the same tick as Enter is entered before it.
- Transparent fixed elements are hit-tested correctly, and a transparent fixed backdrop no longer takes clicks meant for controls drawn above it.
- Fractional font sizes paint at the measured width.

### Performance
- A page on the direct surface can go idle.
- The xrandr monitor layout is cached for five seconds.
- Replay tile grid surfaces are allocated unmanaged.
- Rounded backgrounds are clipped by the painter instead of being re-encoded on the CPU.
- A loop FPS catch-up overrun is guarded.

### Install
```sh
go get github.com/chinmay-sawant/ownframe@v0.0.18
```

The attached archives, `SHA256SUMS` and SBOM come from the supply-chain job.
