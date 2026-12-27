//go:build gui

// Exercises focused field replacement, transfer failures and rendered passage offsets.
// All clipboard content in these tests is synthetic.
package gui

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestDocumentControlLifetime(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		copies, pastes := 0, 0
		g.runtimeInfo.CopyText = func(string) error {
			copies++
			return nil
		}
		g.runtimeInfo.PasteText = func() (string, error) {
			pastes++
			return "replacement", nil
		}
		open := func(path string) *widget.Container {
			*w = workspacePanel{id: "p", path: path, mode: "file", base: "same", editing: true, lines: []string{"original"}}
			c := widget.NewContainer()
			g.fileDocument(c, w)
			c.Validate()
			if !g.currentWorkspacePage(w.id, w.mode) {
				t.Fatal("missing fixture page", width)
			}
			return c
		}
		click := func(c *widget.Container, name string) {
			t.Helper()
			b := findButtonByLabel(c, name)
			if b == nil {
				t.Fatal("missing document control", name)
			}
			b.Click()
			event.ExecuteDeferred()
		}
		old := open("before")
		reopened := open("after")
		detached := w.surface
		current := open("after")
		s := w.surface
		s.caret = 1
		s.undo, s.redo = []string{"older"}, []string{"newer"}
		controls := []string{"Select all", "Copy selection", "Undo", "Redo", "Paste"}
		detached.insert("late input")
		for _, name := range controls {
			click(old, name)
			click(reopened, name)
			if s.body != "original" || s.anchor != 0 || s.caret != 1 || copies+pastes+len(recorder.requests) != 0 {
				t.Fatal("delayed control reached a replacement file", width, name)
			}
		}
		activate := func(name string) {
			t.Helper()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			targets := g.bodyTargets()
			for i, target := range targets {
				if focusLabel(target.w) == name {
					g.focusBody(targets, i)
					g.routeNavigation(image.Point{}, false, width == 390, width != 390, 0)
					event.ExecuteDeferred()
					return
				}
			}
			t.Fatal("missing rendered document control", width, name)
		}
		activate("Select all")
		activate("Copy selection")
		activate("Paste")
		if s.body != "replacement" || copies != 1 || pastes != 1 {
			t.Fatal("current document clipboard unavailable", width)
		}
		activate("Undo")
		if s.body != "original" {
			t.Fatal("undo did not restore document")
		}
		activate("Redo")
		if s.body != "replacement" || len(recorder.requests) != 3 {
			t.Fatal("redo did not restore draft")
		}
		w.freezeDocument()
		click(current, "Paste")
		w.surface = nil
		for _, name := range controls {
			click(current, name)
		}
		if copies != 1 || pastes != 1 || len(recorder.requests) != 3 {
			t.Fatal("inactive controls accessed clipboard or draft")
		}
	}
}

func TestClipboardFieldRanges(t *testing.T) {
	g := NewGame()
	defer g.Close()
	f := g.newProjectInput("é foo foo", ignoreDocumentTextChange)
	f.CursorMoveEnd()
	for range 3 {
		f.CursorMoveLeft()
	}
	g.runtimeInfo.PasteText = func() (string, error) {
		return "🙂", nil
	}
	g.fieldClipboard(f, ebiten.KeyV)
	if f.GetText() != "é foo 🙂foo" {
		t.Fatal("paste at Unicode caret", f.GetText())
	}
	f.SelectAll()
	g.runtimeInfo.CopyText = func(value string) error {
		if value != f.GetText() {
			t.Fatal("inexact Unicode copy")
		}
		return errors.New("Clipboard write refused.")
	}
	g.fieldClipboard(f, ebiten.KeyX)
	a, b, ok := fieldSelection(f)
	if !ok || a != 0 || b != 10 || f.GetText() != "é foo 🙂foo" {
		t.Fatal("failed cut mutated field", a, b)
	}
	g.runtimeInfo.PasteText = func() (string, error) {
		return "", nil
	}
	g.fieldClipboard(f, ebiten.KeyV)
	if f.GetText() != "é foo 🙂foo" {
		t.Fatal("empty paste erased selection")
	}
}

func TestClipboardMarkdownOffsets(t *testing.T) {
	for _, width := range []int{46, 480} {
		m := layoutMarkdown("**café** foo foo 🙂  \nnext\n\n```\n  x\n    y\n```", width, 14)
		got := strings.TrimSuffix(m.plain.String(), "\n")
		if got != "café foo foo 🙂\nnext\n  x\n    y" {
			t.Fatalf("%d: %q", width, got)
		}
		for _, r := range m.runs {
			if r.fill == nil && m.plain.String()[r.start:r.start+len(r.value)] != r.value {
				t.Fatal("run offset", r)
			}
		}
	}
}

func TestPasteDiagnosticsPreserveSelection(t *testing.T) {
	g := NewGame()
	defer g.Close()
	f := g.newProjectInput("keep me", ignoreDocumentTextChange)
	f.SelectAll()
	for _, tc := range []struct {
		value string
		err   error
		want  string
	}{
		{"", nil, "Nothing to paste."},
		{"a\x00b", nil, "NUL character"},
		{"\xff", nil, "invalid UTF-8"},
		{"", errors.New("Clipboard access denied by policy."), "denied by policy"},
	} {
		g.runtimeInfo.PasteText = func() (string, error) {
			return tc.value, tc.err
		}
		g.fieldClipboard(f, ebiten.KeyV)
		if !strings.Contains(g.clipboardNotice.message, tc.want) || f.GetText() != "keep me" {
			t.Fatal("incorrect diagnostic or paste changed selection", g.clipboardNotice.message)
		}
	}
	g.runtimeInfo.PasteText = func() (string, error) {
		return "recovered", nil
	}
	g.fieldClipboard(f, ebiten.KeyV)
	if f.GetText() != "recovered" || g.clipboardNotice.message != "" {
		t.Fatal("retry lost selection or retained stale error")
	}
}
