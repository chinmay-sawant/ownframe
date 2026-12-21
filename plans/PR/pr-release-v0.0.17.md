## Summary

- Prepares v0.0.17: moves the blinkless pin to the tagged `v0.2.1`, updates the install and badge strings to `v0.0.17`, and adds the release body.

## Changes

- `go.mod`, `go.sum`: `github.com/chinmay-sawant/blinkless v0.2.1`.
- `README.md`, `frontend/src/Home.jsx`, `frontend/src/main.jsx`, `frontend/scripts/check-site.mjs`: `v0.0.17`.
- `plans/PR/release-v0.0.17.md`: GitHub Release body.

## Test plan

- [x] `make test TEST_P=2` exits 0.
- [x] `make lint` passes.
- [ ] CI green before merge.

## Related issues

None.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
