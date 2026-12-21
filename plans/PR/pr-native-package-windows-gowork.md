## Summary

- Fixes the master `native-package (windows-latest)` failure from run 50792361812 (merge of #171).
- `scripts/package.sh` wrote POSIX-style `/d/a/...` paths into its throwaway `go.work`; `go.exe` read them as relative to the temp directory.

---

## Motivation / context

- Failing log: `go: cannot load module C:\Users\RUNNER~1\AppData\Local\Temp\tmp.XXXX\d\a\ownframe\ownframe listed in go.work file`. The `\d\a\...` tail is Git Bash's `/d/a/...` joined onto the go.work directory.
- Issues: none

---

## Changes

### scripts/package.sh

- Convert `root` and `examples_dir` with `cygpath -m` (giving `D:/a/...`) before writing them into `go.work`, only when `cygpath` exists. Linux and macOS write the same paths as before.
- Replace `go build -C dir ./example` with `(cd dir && go build <module>/<example>)`. Git Bash handed go.exe a POSIX path and the `./login` pattern, and go reported the example as outside the workspace even with a correct go.work. Building by import path avoids the directory lookup.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None |
| **Memory** | None |
| **Behavior / correctness** | Windows packaging finds both modules |
| **API / CLI** | None |
| **Dependencies** | None |
| **Binary size / build time** | None |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [x] `sh -n scripts/package.sh`, `sh scripts/package_test.sh`: exit 0
- [x] `make lint`: exit 0
- [x] `sh scripts/package.sh login` on Linux, full build: exit 0
- [x] `native-package` windows-latest and macos-latest via `[ci only=native-package]` push (run 50831967980): both success

---

## Diff stat

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.sh` | 1 | 10 | 1 |
| **Total** | **1** | **10** | **1** |

Related issues: Relates to #171

🤖 Generated with [Claude Code](https://claude.com/claude-code)
