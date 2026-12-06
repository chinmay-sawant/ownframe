## Summary

Pin the published Blinkless `v0.1.15` in the root and examples modules and add the OwnFrame `v0.0.15` release notes. Blinkless `v0.1.15` has no engine change, so this release carries no behavior change.

---

## Motivation / context

- Blinkless `v0.1.15` is published. OwnFrame pinned `v0.1.14`.
- The `examples` module must pin the same Blinkless version as the root module.
- Follow-up: after this PR merges and `v0.0.15` is tagged, a second PR pins `ownframe v0.0.15` in `examples/go.mod` and updates the website install command.

---

## Changes

### Dependencies

- `go.mod`, `go.sum`: `github.com/chinmay-sawant/blinkless` `v0.1.14` to `v0.1.15`.
- `examples/go.mod`, `examples/go.sum`: same pin.

### Release notes

- `plans/v0.0.15/release/release-v0.0.15.md`, shaped like the `v0.0.14` notes and summarizing the Blinkless `v0.1.15` release.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None. |
| **Memory** | None. |
| **Behavior / correctness** | None. Blinkless `v0.1.15` fixes a race in its own SVG tests. |
| **API / CLI** | None. |
| **Dependencies** | `blinkless` `v0.1.14` to `v0.1.15` in both modules. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [ ] `make plans-check examples-check docs-check`
- [ ] `make module-check`
- [ ] CI: `make test`, `make lint`, `make test-race`

### Commands

```sh
make plans-check examples-check
make module-check
```

---

## Related issues

- Relates to #140

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [ ] Related issues filled with real ticket IDs

---

## Follow-ups (out of scope)

- Tag `v0.0.15`, then open the examples PR (`ownframe v0.0.15` pin, site install command) and tag `examples/v0.0.15`.

---
## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 2 | 143 | 0 |
| `.mod` | 2 | 2 | 2 |
| `.sum` | 2 | 4 | 4 |
| **Total** | **6** | **149** | **6** |
