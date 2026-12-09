package picker

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/nik-makarov/cdd/internal/platform"
)

func TestPasteRequiresReviewInBothViews(t *testing.T) {
	for _, mode := range []viewMode{outlineView, panesView} {
		t.Run(mode.String(), func(t *testing.T) {
			root := fixture(t)
			m := loadBrowser(t, root)
			if mode == outlineView {
				m = loadOutline(t, root)
			}
			m = focus(t, m, "Alpha")
			dir := m.focusedPath()
			m.clipboardEntry("paste-entry")
			if m.action.kind != "prepare-paste" || m.action.path != dir {
				t.Fatal("paste must target the highlighted folder")
			}
			read := m.action
			m.action = externalAction{}
			m = press(m, "enter", "")
			if m.action.kind != "" || m.selected != "" {
				t.Fatal("Enter acted before the clipboard was read")
			}
			p, err := platform.PrepareCopy(filepath.Join(root, "regular-file"), dir)
			if err != nil {
				t.Fatal(err)
			}
			m.finishAction(read, actionResult{entry: p})
			m.width, m.height = 32, 20
			view := strings.Join(strings.Fields(m.view()), "")
			if !strings.Contains(view, strconv.Quote(p.Destination())) || !strings.Contains(view, "Enterpaste") {
				t.Fatal("confirmation must show the complete wrapped destination", m.view())
			}
			m = press(m, "esc", "")
			if m.action.kind != "" || m.paste != nil || m.focusedPath() != dir {
				t.Fatal("escape must cancel and keep focus")
			}
			if _, err := os.Lstat(p.Destination()); !os.IsNotExist(err) {
				t.Fatal("paste wrote before confirmation")
			}
			m.clipboardEntry("paste-entry")
			m.finishAction(m.action, actionResult{entry: p})
			m.action = externalAction{}
			m.height = 2
			m = press(m, "enter", "")
			if m.action.kind != "" {
				t.Fatal("accepted a destination that cannot be displayed")
			}
			m.height = 3
			pathRows := m.pastePathRows()
			for range pathRows {
				m = press(m, "down", "")
			}
			if m.paste.scroll != len(pathRows)-1 || !strings.Contains(m.view(), pathRows[len(pathRows)-1][0].text) {
				t.Fatal("long destination could not be reviewed by scrolling")
			}
			m.height = 20
			m = press(m, "enter", "")
			a := m.action
			if a.kind != "paste-entry" || a.paste != p {
				t.Fatal("confirmation did not queue the displayed copy")
			}
			m.action = externalAction{}
			m = press(m, "enter", "")
			if m.action.kind != "" {
				t.Fatal("confirmed twice while busy")
			}
			err = runExternalAction(t.Context(), a, "darwin")
			m.finishAction(a, actionResult{err: err})
			if err != nil || m.paste != nil || m.notice != "Pasted: "+p.Destination() || m.focusedPath() != dir || m.selected != "" {
				t.Fatal("paste did not finish in place", err)
			}
			m = focus(t, m, "regular-file")
			m.clipboardEntry("paste-entry")
			if m.action.path != root {
				t.Fatal("pasting on a file must use its parent")
			}
		})
	}
}

func TestFileClipboardShortcuts(t *testing.T) {
	for _, tt := range []struct{ seq, key string }{
		{"99;9u", "copy-entry"}, {"118;9u", "paste-entry"}, {"118;73:1u", "paste-entry"},
		{"99;9:2u", ""}, {"118;9:3u", ""}, {"99;10u", ""}, {"118;5u", ""},
	} {
		key := decodeCSIKey(tt.seq, "darwin")
		if key.name != tt.key || key.text != "" || decodeCSIKey(tt.seq, "linux").name != "" {
			t.Fatalf("unexpected shortcut for %q: %+v", tt.seq, key)
		}
	}
	m := focus(t, loadOutline(t, fixture(t)), "regular-file")
	if !m.handle(decodeCSIKey("99;5u", "darwin")) || m.action.kind != "" {
		t.Fatal("Ctrl+C must still cancel")
	}
	if runtime.GOOS != "darwin" {
		return
	}
	for _, tt := range []struct{ shortcut, button string }{
		{"99;9u", "[ Copy ]"},
		{"118;9u", "[ Paste ]"},
	} {
		key := decodeCSIKey(tt.shortcut, "darwin")
		clicked := m
		clicked.width, clicked.height = 42, 24
		found := clickEntryButton(t, &clicked, tt.button)
		keyed := m
		keyed.handle(key)
		if !found || keyed.action.kind == "" || keyed.action != clicked.action {
			t.Fatalf("keyboard and button disagree for %q", key.name)
		}
		for _, field := range []string{"/", "n", "N", "r", "trash"} {
			modal := press(m, field, field)
			modal.handle(key)
			if modal.action.kind != "" || modal.paste != nil {
				t.Fatalf("clipboard shortcut interrupted %q", field)
			}
		}
	}
}

func TestPasteConflictButtonsAndFinalConfirmation(t *testing.T) {
	root := fixture(t)
	parent := filepath.Join(root, "Alpha")
	dest := filepath.Join(parent, "project")
	source := filepath.Join(t.TempDir(), "project")
	file := "quote '\\n \u754c.txt"
	for _, dir := range []string{source, dest} {
		if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "nested", file), []byte(dir), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "new"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m := focus(t, loadOutline(t, root), "Alpha")
	m.width, m.height = 36, 26
	start := func() {
		t.Helper()
		m.clipboardEntry("paste-entry")
		p, err := platform.PrepareCopy(source, m.action.path)
		if err != nil {
			t.Fatal(err)
		}
		m.finishAction(m.action, actionResult{entry: p})
		m.action = externalAction{}
	}
	click := func(label string) {
		t.Helper()
		if !clickEntryButton(t, &m, label) {
			t.Fatalf("missing button %q in\n%s", label, m.view())
		}
	}
	review := func(choice platform.PasteChoice) {
		t.Helper()
		a := m.action
		if a.kind != "review-paste" || a.choice != choice || a.paste == nil {
			t.Fatalf("expected %s, got %+v", choice, a)
		}
		m.action = externalAction{}
		result := runBrowserAction(t.Context(), a)
		m.finishAction(a, result)
		if result.err != nil {
			t.Fatal(result.err)
		}
	}

	start()
	m = press(m, "enter", "")
	if m.action.kind != "" {
		t.Fatal("Enter accepted an unresolved conflict")
	}
	click("[ Merge  m ]")
	review(platform.Merge)
	click("[ Cancel  Esc ]")
	if m.paste != nil || m.focusedPath() != parent {
		t.Fatal("cancel did not preserve selection")
	}
	if _, err := os.Lstat(filepath.Join(dest, "new")); !os.IsNotExist(err) {
		t.Fatal("cancel left an unconfirmed copy", err)
	}

	start()
	click("[ Skip  s ]")
	review(platform.Skip)
	if m.paste != nil || m.notice != "Nothing to paste" {
		t.Fatal("skipping the root should finish without copying")
	}

	start()
	click("[ Merge all  M ]")
	review(platform.MergeAll)
	if strings.Contains(m.view(), "[ Merge") || !strings.Contains(m.view(), "[ Skip all  S ]") {
		t.Fatal("wrong controls for conflicting files", m.view())
	}
	click("[ Skip all  S ]")
	review(platform.SkipAll)
	m = press(m, "esc", "")

	start()
	m = press(m, "M", "M")
	review(platform.MergeAll)
	click("[ Keep both  k ]")
	review(platform.KeepBoth)
	alt := filepath.Join(dest, "nested", strings.TrimSuffix(file, ".txt")+" copy.txt")
	rendered := strings.Join(strings.Fields(plainFrame(m.view())), "")
	if !strings.Contains(rendered, strings.Join(strings.Fields(strconv.Quote(alt)), "")) {
		t.Fatal("missing full alternate path at confirmation", m.view())
	}
	m = press(m, "enter", "")
	a := m.action
	if a.kind != "paste-entry" {
		t.Fatal("final confirmation did not queue the copy")
	}
	err := runExternalAction(t.Context(), a, "darwin")
	m.finishAction(a, actionResult{err: err})
	if err != nil || m.paste != nil || m.selected != "" || m.focusedPath() != parent {
		t.Fatal("paste did not finish in place", err, m.message)
	}
	if data, err := os.ReadFile(alt); err != nil || string(data) != source {
		t.Fatal("missing incoming file", err)
	}
	if data, err := os.ReadFile(filepath.Join(dest, "nested", file)); err != nil || string(data) != dest {
		t.Fatal("original file changed", err)
	}
}
