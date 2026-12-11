//go:build linux && !android

package filepick

import (
	"context"
	"os/exec"
	"strings"
)

func fromWindowsPath(ctx context.Context, picked string) (string, error) {
	if err := requireCtx(ctx); err != nil {
		return "", err
	}
	if !safeWindowsPath(picked) {
		return "", ErrCanceled
	}
	if linux, ok := uncToWSL(picked); ok {
		return linux, nil
	}
	if picked == "" || strings.ContainsRune(picked, '\x00') {
		return "", ErrCanceled
	}
	//nolint:gosec // reason: picked is the local file-dialog choice, already rejected when empty or with NUL/control via safeWindowsPath.
	out, err := exec.CommandContext(ctx, wslpathBin(), "-u", picked).Output()
	if err != nil {
		debugf("wslpath -u %q failed: %v", picked, err)

		return "", ErrCanceled
	}
	linux := strings.TrimRight(string(out), "\r\n")
	if linux == "" || !strings.HasPrefix(linux, "/") || hasDotSegment(linux) {
		return "", ErrCanceled
	}

	return linux, nil
}

// wslpathBin finds wslpath, falling back to its standard location.
func wslpathBin() string {
	if path, err := exec.LookPath("wslpath"); err == nil {
		return path
	}

	return "/usr/bin/wslpath"
}

// uncToWSL turns \\wsl.localhost\Distro\path and \\wsl$\Distro\path
// into the Linux path under the root.
func uncToWSL(picked string) (string, bool) {
	if !safeWindowsPath(picked) {
		return "", false
	}

	for _, prefix := range []string{`\\wsl.localhost\`, `\\wsl$\`} {
		rest, ok := strings.CutPrefix(picked, prefix)
		if !ok {
			continue
		}

		_, after, found := strings.Cut(rest, `\`)
		if !found {
			return "/", true
		}

		out := "/" + strings.ReplaceAll(after, `\`, "/")
		if hasDotSegment(out) {
			return "", false
		}

		return out, true
	}

	return "", false
}
