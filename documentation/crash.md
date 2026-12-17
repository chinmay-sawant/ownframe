# Crash reports

`Run` stores a startup or window failure in a report file and returns the original error without the file path: a panic goes through the recover, and any other startup or window error goes through the same writer with the error as the reason. A canceled context or a deadline returns that error and writes no file. `LastReportPath` exposes the file path. `BindMobile` recovers a panic on its own goroutine. `Serve` recovers a handler panic into HTTP 500 and writes no report file. The process does not panic again, and the file is not uploaded. In a browser build the recover still runs and returns an error, but no file is written, because Go's wasm file operations return an error there.

```go
if err := ownframe.SetCrashDir(dir); err != nil {
    return err
}
path, err := ownframe.Report("Hello", "disk full")
```

`Report` is the same writer, for a caller that already has a reason and does not want to panic. `SetCrashDir` points both `Report` and a recovered panic at `dir`. It returns an error when `dir` is empty or unsafe, and stores a cleaned path.

The default folder is `ownframe/crashes` under `os.UserConfigDir`.
If that directory cannot be resolved, the folder is `ownframe-crashes-<uid>`
(or sanitized username / `user`) under `os.TempDir`. `Write` creates or reuses
that folder with mode `0700` and writes each report with mode `0600`.
`SetCrashDir` rejects empty or unsafe
paths before replacing a previously configured directory.

The file name starts with a UTC timestamp `20060102-150405`. A second write in that same second gets a numeric suffix. The body contains the title, the reason, `runtime.Version()`, and `debug.Stack()`.

A nil page passed to `Serve` or `BindMobile` still returns bare `ErrNilPage` from the existing prepare check. `Run` wraps it in the report error above, which keeps `ErrNilPage` for `errors.Is` without naming the file. The recover does not call `Title` on a nil page.

A panic inside the Ebiten update loop is caught only when it unwinds through `Run` on that same goroutine.

The [crash example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/crash) sets the folder to `crashes/`, writes a manual report from one button, and panics from another.

## Library log messages

Messages with no caller to return an error to (a recovered panic in a background goroutine, a failed write in the `-web` preview server, a debug listener starting) go through one `*slog.Logger`. `ownframe.SetLogger(l)` sets it, `SetLogger(nil)` restores `slog.Default`, and `slog.Default` writes through the standard `log` package unless the app has set its own default. Call it once before `New` or `Run`. Messages carry fields such as `panic`, `name` and `err`, and the preview server still passes error text through `localhttp.SanitizeLine`.

## Trust boundary

Crash reports are local diagnostics. They can contain stack traces, panic text,
page titles, and source paths. The default directory uses mode 0700 and files
use mode 0600, so other local users cannot read them. `Serve` recovers handler
panics into HTTP 500 and does not write a report. `SetCrashDir` is a trusted
path API and accepts any directory the process can write.

Recommended protections:

- On shared machines, call `SetCrashDir` with a user private directory and
  prefer directory mode 0700 and file mode 0600.
- Do not pass titles or reasons derived from untrusted input if they could
  carry secrets.
- Keep crash directories off world readable or network mounts.
- Treat reports as possibly containing source details and avoid surfacing them
  to end users unless filtered.

See the security audit in
[plans/v0.0.2/security](../plans/v0.0.2/security/00-overview-threat-model-and-priority.md).
