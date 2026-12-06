## Summary

Pin the tagged `ownframe v0.0.15` in the examples module and show the `v0.0.15` install command on the website. This is the follow-up to #142, which pinned Blinkless `v0.1.15` and added the release notes.

---

## Motivation / context

- `v0.0.15` is tagged on `master` at the #142 merge.
- `examples/go.mod` pins the latest published `ownframe` tag so the examples build standalone.
- The website install command points at the newest tag.
- Release notes: `plans/v0.0.15/release/release-v0.0.15.md`.

---

## Changes

### Examples module

- `examples/go.mod`, `examples/go.sum`: `ownframe` `v0.0.14` to `v0.0.15`. The `blinkless` pin stays at `v0.1.15`, equal to the root `go.mod`.

### Website

- `frontend/src/Home.jsx`: install command shows `@v0.0.15`.
- `frontend/scripts/check-site.mjs`: the copy-command assertion expects `@v0.0.15`.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None. |
| **Memory** | None. |
| **Behavior / correctness** | None. |
| **API / CLI** | None. |
| **Dependencies** | `ownframe` `v0.0.14` to `v0.0.15` in `examples/go.mod`. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [ ] `make examples-check`
- [ ] CI: `site`, `module`, `lint`, `test`

---

## Related issues

- Relates to #142

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [ ] Related issues filled with real ticket IDs

---

## Follow-ups (out of scope)

- Tag `examples/v0.0.15` after this PR merges.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.jsx` | 1 | 1 | 1 |
| `.md` | 1 | 86 | 0 |
| `.mjs` | 1 | 1 | 1 |
| `.mod` | 1 | 1 | 1 |
| `.sum` | 1 | 2 | 2 |
| **Total** | **5** | **91** | **5** |
