package web

import (
	"bytes"
	"errors"
	"html/template"
	"strings"
	"testing"
)

func renderShell(t *testing.T, data shellData) string {
	t.Helper()

	tpl, err := template.New("shell").Parse(shellHTML)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		t.Fatal(err)
	}

	return buf.String()
}

func TestShellRefreshesFrameWhileWatching(t *testing.T) {
	t.Parallel()

	on := renderShell(t, shellData{Reload: true})
	if !strings.Contains(on, `id="frame"`) || !strings.Contains(on, "setInterval") {
		t.Fatalf("watching shell:\n%s", on)
	}

	off := renderShell(t, shellData{})
	if strings.Contains(off, "setInterval") {
		t.Fatalf("string shell has a script:\n%s", off)
	}
}

func TestShellHasNoIframe(t *testing.T) {
	t.Parallel()

	shell := renderShell(t, shellData{Width: 100, Height: 50, Generation: 7})
	if !strings.Contains(shell, `id="frame"`) {
		t.Fatalf("shell is missing the frame:\n%s", shell)
	}
	for _, gone := range []string{"iframe", "srcdoc", "contentDocument"} {
		if strings.Contains(shell, gone) {
			t.Fatalf("shell still has %q:\n%s", gone, shell)
		}
	}
}

func TestShellIncludesInteractiveScript(t *testing.T) {
	t.Parallel()

	shell := renderShell(t, shellData{Width: 100, Height: 50, Generation: 7})
	for _, want := range []string{`id="frame"`, `usemap="#screen"`, "/state", "/key", "/wheel", "/click", "/type"} {
		if !strings.Contains(shell, want) {
			t.Fatalf("shell is missing %q:\n%s", want, shell)
		}
	}
	if strings.Contains(shell, "window.location.reload") {
		t.Fatalf("shell reloads the whole page:\n%s", shell)
	}
}

func TestReloadNotePrintsOncePerDistinctError(t *testing.T) {
	t.Parallel()

	s := &server{}
	err := errors.New("/tmp/index.html: stat: no such file")

	line, show := s.reloadNote("hot reload: ", err)
	if !show || line != "hot reload: /tmp/index.html: stat: no such file" {
		t.Fatalf("line = %q, show = %v", line, show)
	}

	if _, show := s.reloadNote("hot reload: ", err); show {
		t.Fatal("the same error printed twice")
	}
}
