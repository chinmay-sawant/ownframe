#!/usr/bin/env bash
# Each RunGame test gets its own process. Xvfb is the default session.
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
session=${GRAPHICS_SESSION:-xvfb}
runner=()
case "$session" in
    xvfb)
        for tool in xvfb-run Xvfb xauth; do
            command -v "$tool" >/dev/null || { echo "graphics-check: install $tool (Ubuntu: xvfb xauth libgl1-mesa-dri)" >&2; exit 1; }
        done
        export LIBGL_ALWAYS_SOFTWARE=1
        runner=(xvfb-run -a -s '-screen 0 1920x1080x24')
        ;;
    desktop)
        [[ -n ${DISPLAY:-} ]] || { echo 'graphics-check: desktop mode requires DISPLAY' >&2; exit 1; }
        ;;
    *) echo "graphics-check: unknown GRAPHICS_SESSION: $session (use xvfb or desktop)" >&2; exit 1 ;;
esac
echo "graphics-check: session=$session; DISPLAY=${DISPLAY:-unset}; LIBGL_ALWAYS_SOFTWARE=${LIBGL_ALWAYS_SOFTWARE:-unset}"
export EBITENGINE_GRAPHICS_LIBRARY=opengl
export OWNFRAME_FRAME_GPU_TEST=1
export OWNFRAME_REPLAY_GPU_TEST=1
export OWNFRAME_SCROLLBAR_GPU_TEST=1

run_test() {
    # Do not set HOME or touch the user's Xauthority. xvfb-run owns a temporary cookie.
    # xvfb-run merges the command's stderr into stdout, so the go command can
    # interleave download or module errors with the JSON stream. Surface those
    # lines and still require the named test to emit a pass event.
    "${runner[@]}" \
        go test -p 1 -count=1 -json -timeout=90s -run "^$2$" "$1" |
        python3 -c '
import json, sys
passed = False
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    try:
        event = json.loads(line)
    except json.JSONDecodeError:
        print(line, file=sys.stderr)
        continue
    if "Output" in event:
        print(event["Output"], end="")
    if event.get("Test") == sys.argv[1] and event["Action"] == "pass":
        passed = True
if not passed:
    sys.exit("graphics-check: required test did not pass: " + sys.argv[1])
' "$2"
}

# A missing, renamed, or skipped test is a failure, even when go test exits zero.
run_test ./internal/window TestPartialFrameLeavesTheScreen
run_test ./internal/window TestTranslucentFixedBackdropNoOverblend
run_test ./internal/window TestWindowRepaintPixels
run_test ./internal/window TestWindowSharedHeaderPixels
run_test ./internal/window TestWindowBackdropFilterReplaysFullFrame
run_test ./internal/window TestStickyViewportPixelsAndHits
run_test ./internal/window TestViewportScrollPixels
run_test ./internal/window TestViewportAnimatedReturnPixels
run_test ./internal/window TestViewportDirectAnimationReturnPixels
run_test ./internal/window TestWindowStaticEvents
run_test ./internal/window TestWindowIdleDeadline
if [[ $(go env GOOS) == linux ]]; then
    run_test ./internal/window TestWindowAccessibilityActionWake
fi
run_test ./internal/window TestWindowDevToolsIdle
run_test ./components/chadcn TestManagedInteractionsNative
run_test ./examples/builder/loglens TestSidebarHoverPixels
run_test ./examples/builder/loglens TestCommandBackdropPixelsStableAcrossFrames
run_test ./examples/builder/loglens TestThemeToggleMidTransitionPixels
run_test ./internal/window TestDrawPaintsVerticalThumb
run_test ./internal/window TestWindowZoomedFramePixels
run_test ./internal/replay TestGPUVisibleParity
run_test ./internal/replay TestGPUZoomedDrawMatchesLargerLayout
run_test ./internal/replay TestGPUTextFillBreakModes
run_test ./internal/replay TestGPUTextFillTransformed
run_test ./internal/replay TestGPUTextFillCache
run_test ./internal/replay TestGPUTextFillPerspective
run_test ./internal/replay TestGPUTextFillVertical
run_test ./internal/replay TestGPUTextFillTint
run_test ./internal/replay TestGPUTextStrokeAlpha
run_test ./internal/replay TestGPURectBatchParity
run_test ./internal/replay TestGPUTieEdgesMatchLegacyFill
run_test ./examples/builder/jmap-mail TestScrollbarThumbStaysOnePiece
