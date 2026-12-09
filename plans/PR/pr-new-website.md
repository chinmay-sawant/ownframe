## Summary

- Redesigns the ownframe website (home, benchmarks, docs, how it works) and adds a **What I Learned** section, so visitors can see the live demo, the source and the architecture on one site.
- Documents the loopback debug server and full-process pprof, and fixes the site check that the redesign broke.

---

## Motivation / context

- The site is the first thing people see when they decide whether to try ownframe. It needed a clearer home page, a shorter benchmarks view, searchable docs and an honest account of how the project was built.
- Plans: none; this is website and documentation work.
- Issues: see **Related issues**.

---

## Changes

### Website UI (`frontend/src`)

- Redesigned the home page: a hero, a live WebAssembly demo with `main.go`, `template.html` and `style.css` tabs, a demo picker, a "Get started" section, and a fade-in scroll reveal.
- Rewrote the benchmarks view to show fewer, clearer numbers.
- Added a **How it works** page with an architecture diagram and a card for the loopback debug server and pprof.
- Added docs search, copy buttons on code blocks, Go syntax highlighting and dedicated `ownframegen` pages.
- Added a Claude icon to the team page and footer contribution links.

### Documentation (`documentation/`, `CONTRIBUTING.md`)

- Added `what-we-learned.md`: a TL;DR and collapsible tabs on GoPDFSuit, automated verification, Rust vs. Go, the 777-property CSS catalog, Kage GPU shaders, 2026 AI improvements, what I learned about working with AI, and the 69-day timeline.
- Added a "Debug server and profiling" section to `features.md` and a pprof note to `ui-rendering-and-debugging.md`. It appears under **About** as "Debugging, screenshots & pprof".
- Updated the CSS property count from 600+ to 777 and described the AI-assisted development cycle in `CONTRIBUTING.md`.

### Site check (`frontend/scripts/check-site.mjs`, `home.css`)

- The redesign shrank the home demo frame to about 374 px on phones, so the check clicked at y=417, below the frame. It now clicks the first task row near y=358, which is inside the frame at both widths.
- The check saves the before and after screenshots even when an assertion fails.
- The scroll reveal moved pending sections down 14 px. Anchor links aligned to that shifted box, so **Get started** landed 14 px too high once the section appeared. The reveal now only fades.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | No change to the library. The home page loads the same WebAssembly demo. |
| **Memory** | No change. |
| **Behavior / correctness** | Website only. Anchor links such as **Get started** now land where `scroll-padding-top` puts them. |
| **API / CLI** | No change. |
| **Dependencies** | No change. |
| **Binary size / build time** | No change to library binaries. The site build is unchanged. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Library freeze (until Page wrap)

This PR changes no Go code.

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows
- [x] No new example `ownframe/internal/` imports (`make internal-import-check`)
- [x] No synonym names (`PreviousX` for `X`)
- [x] New exported methods return named types in package `ownframe` or a public subpackage, never `host.Stats` or `*state.Store` unless those types are re-exported in the same PR
- [x] Library code panics only for invariants; new user-facing failure paths return `error`
- [x] `context.Context` is the first parameter when the function already does I/O, cancel, or deadline; no hidden `time.After` that ignores the caller's ctx
- [x] No new examples whose primary purpose is resembling Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `make site-check` (`npm --prefix frontend test`, `scripts/check-generated-site.py`, `npm --prefix frontend run check:site`): passes locally with the nine WebAssembly demos and 140 layout checks.
- [x] `npm --prefix frontend run lint`
- [ ] `make test`, `make lint`, `make test-race`, `make build`: not run locally because no Go code changed. CI `test`, `lint`, `graphics` and `module` passed on `fe7a6ec5`; only `site` failed, and the commit above fixes it.
- [ ] `make run` and `make reference-metrics`: not applicable, no detector surface changed.

### Commands

```sh
make site-check
npm --prefix frontend run lint
```

---

## Screenshots / sample output

```
PASS: demos/workspace-inspector WASM loaded
PASS: 140 layout checks, themes, mobile menu, anchors, showcase, keyboard focus, and images.
```

---

## Related issues

- None identified.

---

## PR metadata checklist (author)

- [x] Self-assigned
- [x] Labels applied (`documentation`, `enhancement`)
- [x] No related ticket applies
- [x] Filled body committed under `plans/PR/pr-new-website.md`

---

## Follow-ups (out of scope)

- Replace the fixed click coordinates in `check-site.mjs` with a lookup that does not depend on the demo layout.

---

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API / CLI changes documented
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] New exported methods return named `ownframe` types (not `host.Stats` / `*state.Store` unless re-exported here)
- [ ] New rules have fixture coverage when applicable
- [ ] PR has assignee and labels
- [ ] Related issues use correct Closes/Relates keywords
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.css` | 5 | 469 | 322 |
| `.html` | 1 | 1 | 1 |
| `.js` | 2 | 70 | 10 |
| `.json` | 1 | 11 | 0 |
| `.jsx` | 6 | 601 | 308 |
| `.md` | 9 | 357 | 12 |
| `.mjs` | 1 | 5 | 2 |
| `.svg` | 1 | 1 | 0 |
| **Total** | **26** | **1515** | **655** |
