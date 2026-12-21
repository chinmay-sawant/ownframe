# Ownframe versus MyGo: a thousand-row table

This page records one measured comparison: the same styled table built with
ownframe and with MyGo native UI, run headless, with real numbers for time and
memory and a note on what each toolkit makes easy or hard. The harness is in
`ownframe-examples/benchmarks/`. For the broader feature comparison see
[Compare with MyGo](compare-mygo.md).

## What was measured

Both apps draw a header, a dark column row, and N rows with alternating white
and gray backgrounds. Clicking a row tints it blue and updates a readout line.
N is 100, 1,000 or 4,000.

- `benchmarks/ownframe/main.go` builds the table with the UI builder and lays it
  out through blinkless.
- `benchmarks/mygo/main.go` builds it with MyGo `v0.7.4` and its headless
  `ui.NewTester` (800 by 600). It is an isolated module because MyGo needs Go
  1.27.3 or newer.
- `benchmarks/run.sh` runs each case as its own process (5 times by default;
  the tables below use 7) and takes the median. Peak RSS comes from `/usr/bin/time`. The tables below come from
  `benchmarks/report`.

Both sides click the same two rows (Item 5 and Item 6), alternately, so every
click changes the selection. Every row is built on every update on both sides.

Two ownframe variants appear in the numbers:

- **ownframe** rebuilds the whole tree and calls `View.Update` on every click.
  This is the like-for-like match for MyGo, which rebuilds its whole view.
- **ownframe, direct patch** edits only the three changed elements (the old
  row, the new row and the readout) through `Page.PatchElements`.

One difference favors ownframe: MyGo's tester paints every frame in software
(`ui/headless.go`, `present` calls `h.img.Render`), while the ownframe harness
stops at layout. I could not get a reliable ownframe paint number headless, so
paint is not in either column of ownframe. Read the click gap as conservative.
All numbers come from one WSL2 machine, measured while it was idle.

## Results

Lower is better. **Faster** compares plain ownframe with MyGo. Numbers are the median of 7 runs on an idle machine, built from the released ownframe and blinkless versions pinned in `ownframe-examples/go.mod`.

### First build and layout (cold, first work in the process)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 4.41 ms | 4.55 ms | 75.8 ms | **ownframe** | 17.2x |
| 1,000 | 30.7 ms | 30.0 ms | 106 ms | **ownframe** | 3.5x |
| 4,000 | 121 ms | 120 ms | 209 ms | **ownframe** | 1.7x |

MyGo pays a fixed start-up cost of about 70 ms, so the gap is largest on small
tables.

### Second build and layout in the same process (warm)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 2.59 ms | 2.64 ms | 2.00 ms | **MyGo** | 1.3x |
| 1,000 | 27.4 ms | 27.0 ms | 14.5 ms | **MyGo** | 1.9x |
| 4,000 | 114 ms | 111 ms | 144 ms | **ownframe** | 1.3x |

### Select a row and update the view (per click)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 0.43 ms | 0.13 ms | 0.73 ms | **ownframe** | 1.7x |
| 1,000 | 3.51 ms | 0.75 ms | 4.68 ms | **ownframe** | 1.3x |
| 4,000 | 15.3 ms | 4.55 ms | 32.2 ms | **ownframe** | 2.1x |

### Memory allocated per click

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 364 KiB | 110 KiB | 5.31 KiB | **MyGo** | 68.6x |
| 1,000 | 3,270 KiB | 718 KiB | 104 KiB | **MyGo** | 31.6x |
| 4,000 | 16,258 KiB | 6,665 KiB | 525 KiB | **MyGo** | 30.9x |

### Peak RSS of the whole process

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 39.6 MiB | 36.8 MiB | 33.3 MiB | **MyGo** | 1.19x |
| 1,000 | 72.8 MiB | 62.3 MiB | 65.7 MiB | **MyGo** | 1.11x |
| 4,000 | 165.3 MiB | 163.4 MiB | 185.5 MiB | **ownframe** | 1.12x |


## Windows run

The same two harnesses also ran natively on Windows, as one self-contained
executable built by `ownframe-examples/benchmarks/windows/build.sh`. It embeds
both harnesses, unpacks them under the user's Downloads folder, runs every case
as its own process 7 times, writes one report text file to Downloads, and
removes the unpacked files. It writes nothing outside Downloads. The machine
is the same 24-logical-CPU computer as the WSL2 run; Windows load was not
measured, so "idle" is not confirmed. Same builds as above: the pinned ownframe
and blinkless releases.

#### First build and layout (cold, first work in the process)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 4.34 ms | 4.56 ms | 14.4 ms | **ownframe** | 3.31x |
| 1000 | 29.2 ms | 28.8 ms | 41.0 ms | **ownframe** | 1.41x |
| 4000 | 108 ms | 109 ms | 135 ms | **ownframe** | 1.25x |

#### Second build and layout in the same process (warm)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 2.60 ms | 2.17 ms | 1.64 ms | **MyGo** | 1.59x |
| 1000 | 24.4 ms | 24.2 ms | 11.0 ms | **MyGo** | 2.21x |
| 4000 | 105 ms | 103 ms | 116 ms | **ownframe** | 1.11x |

#### Select a row and update the view (per click)

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 0.42 ms | 0.12 ms | 0.80 ms | **ownframe** | 1.91x |
| 1000 | 3.39 ms | 0.73 ms | 4.72 ms | **ownframe** | 1.39x |
| 4000 | 14.4 ms | 4.26 ms | 33.6 ms | **ownframe** | 2.33x |

#### Memory allocated per click

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 364.7 KiB | 112.8 KiB | 5.4 KiB | **MyGo** | 67.67x |
| 1000 | 3255.0 KiB | 721.8 KiB | 103.6 KiB | **MyGo** | 31.41x |
| 4000 | 16232.5 KiB | 6648.6 KiB | 525.5 KiB | **MyGo** | 30.89x |

#### Peak working set of the whole process

| Rows | ownframe | ownframe, direct patch | MyGo | Faster | By |
|---:|---:|---:|---:|---|---:|
| 100 | 36.0 MiB | 33.0 MiB | 24.1 MiB | **MyGo** | 1.50x |
| 1000 | 69.1 MiB | 59.4 MiB | 56.4 MiB | **MyGo** | 1.23x |
| 4000 | 170.4 MiB | 149.3 MiB | 181.9 MiB | **ownframe** | 1.07x |

Compared with the WSL2 run:

- The winners are the same on every row.
- Ownframe's numbers barely move. A click at 4,000 rows is 14.4 ms on Windows
  and 15.3 ms on WSL2; the direct patch is 4.26 ms and 4.55 ms.
- MyGo starts much faster on Windows: the cold build at 100 rows is 14.4 ms
  against 75.8 ms. Ownframe's cold-build lead at 100 rows shrinks from 17x to
  3.3x.
- MyGo's click time and allocation per click are the same on both systems.
- MyGo's peak memory is lower on Windows at small sizes (24.1 MiB against
  33.3 MiB at 100 rows). At 4,000 rows it varies from run to run, with one run
  at 224 MiB, so read that row loosely.

### How the two runs differ

| | WSL2 (Linux) | Windows |
|---|---|---|
| Runner | `benchmarks/run.sh` | `benchmarks/windows` executable |
| Peak memory | max RSS from `/usr/bin/time` (kernel, measured from outside) | peak working set from `psapi`, read by each harness itself at exit |
| Operating system | Linux kernel in a Hyper-V virtual machine | Windows, native |
| MyGo platform code | its Linux backend | its Windows backend |
| Machine load | load average checked (0.35) | not measured |
| Harness, rows, clicks, builds | the same | the same |

Working set and RSS both count the resident pages of the process, but the
operating systems count shared pages differently, so compare the memory
columns within one system, not across the two.

## Why a click used to be slow

The first run, on a busy machine, showed a click at 1,000 rows taking 23.3 ms,
nearly five times slower than MyGo. A CPU profile showed `View.Update` calling `renderFull`, which
re-laid-out every row. The cause was the benchmark, not the toolkit:

- `View.Update` patches only the elements that changed, and `diffTree` refuses
  to patch a changed element that has no `id` (`ui/diff.go`, the
  `lastID == ""` check). The readout text had no id, so each click fell back to
  a full render. Giving it one cut the click to 3.51 ms on the idle machine.
- What remains per click is work proportional to table size: rebuilding the
  element tree in the app, serializing it to HTML, diffing it and hashing the
  source. Only about 12% of the profile was the actual relayout of the changed
  rows. Patching the three changed elements directly skips the rest.
- A direct patch still allocates 718 KiB at 1,000 rows. The profile points at
  work inside blinkless that grows with page size: recomputing the text of
  every ancestor element on each patch, and cloning the whole display list per
  patch batch.

The id requirement is silent. A missing id costs speed and raises no error.

## Limits found

- ownframe rejects a page of more than 20,000 elements (`MaxDOMNodes`,
  `internal/page/source/source.go`). Each row here costs four, so the table tops
  out near 5,000 rows, and a 10,000-row run fails with "template has too many
  elements". That is why the largest size is 4,000.
- MyGo needs Go 1.27.3 or newer.

## Developer experience

| | ownframe | MyGo |
|---|---|---|
| View code for the table | 34 lines | 36 lines |
| Whole harness file | 136 lines | 108 lines |
| Row click | an action string, an id, and a handler that parses the string | `if row.Clicked() { s.selected = i }` |
| Styling | builder methods that mirror CSS, or HTML and CSS | Go methods such as `Gap(12)` |
| Harness binary | 46.5 MB, 529 packages | 8.9 MB, 175 packages |
| Extra configuration for this table | none | none |

- The view code is about the same size. Click handling takes more steps in
  ownframe.
- The missing-id slowdown above is an ownframe trap that MyGo's inline
  `Clicked()` does not have.
- ownframe's draw is that you write HTML and CSS you already know. This run does
  not measure that.
- MyGo's virtualized `List` was not tested, and neither was a windowed ownframe
  table.

## Reproduce

```sh
cd ownframe-examples
sh benchmarks/run.sh 7              # Linux or WSL2; builds the pinned releases
sh benchmarks/windows/build.sh      # builds benchmarks/windows/out/ownframe-mygo-bench.exe
```

Run the executable on Windows. It writes
`ownframe-mygo-bench-results.txt` to the Downloads folder.

MyGo's module builds with `GOTOOLCHAIN=auto`; both scripts do that.
`run.sh` builds with `GOWORK=off`, so the numbers describe the released code;
set `GOWORK` to a workspace file to measure local checkouts. The raw rows and
the report land in `benchmarks/out/`.
