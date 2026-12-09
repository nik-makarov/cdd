package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writePasteFile(t *testing.T, root, path, content string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func checkPasteFile(t *testing.T, root, path, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, path))
	if err != nil || string(got) != want {
		t.Fatalf("%q = %q, %v; want %q", path, got, err, want)
	}
}

func TestMergeReviewsFilesBeforeWriting(t *testing.T) {
	for _, all := range []bool{false, true} {
		source := filepath.Join(t.TempDir(), "folder")
		parent := t.TempDir()
		dest := filepath.Join(parent, "folder")
		for _, name := range []string{"new", "sub/one", "sub/one copy", "sub/two", "sub/three", "sub/.hidden"} {
			writePasteFile(t, source, name, "incoming")
		}
		for _, name := range []string{"extra", "sub/one", "sub/two", "sub/three"} {
			writePasteFile(t, dest, name, "existing")
		}
		p, err := PrepareCopy(source, parent)
		if err != nil {
			t.Fatal(err)
		}
		folders, files := 0, 0
		for c := p.Conflict(); c != nil; c = p.Conflict() {
			if err := p.Run(t.Context()); err == nil {
				t.Fatal("accepted an unresolved conflict")
			}
			choice := Skip
			if c.CanMerge() {
				folders++
				choice = Merge
				if all {
					choice = MergeAll
				}
			} else {
				files++
				if c.Destination() == filepath.Join(dest, "sub/one") {
					choice = KeepBoth
				} else if all {
					choice = SkipAll
				}
			}
			if err := p.Resolve(t.Context(), choice); err != nil {
				t.Fatal(err)
			}
		}
		if all && (folders != 1 || files != 2) || !all && (folders != 2 || files != 3) {
			t.Fatalf("merge all=%t: asked about %d folders and %d files", all, folders, files)
		}
		if _, err := os.Lstat(filepath.Join(dest, "new")); !os.IsNotExist(err) {
			t.Fatal("review wrote to destination", err)
		}
		if !slices.Equal(p.AlternatePaths(), []string{filepath.Join(dest, "sub/one copy 2")}) {
			t.Fatal("alternate must leave room for the incoming sibling", p.AlternatePaths())
		}
		if err := p.Run(t.Context()); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"new", "sub/.hidden", "sub/one copy", "sub/one copy 2"} {
			checkPasteFile(t, dest, name, "incoming")
		}
		for _, name := range []string{"extra", "sub/one", "sub/two", "sub/three"} {
			checkPasteFile(t, dest, name, "existing")
		}
	}
}

func TestPasteAliasAndTopLevelKeepBoth(t *testing.T) {
	parent := t.TempDir()
	source := filepath.Join(parent, ".project.v1")
	writePasteFile(t, source, "notes", "incoming")
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(parent, alias); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{alias, t.TempDir()} {
		if dest != alias {
			writePasteFile(t, dest, ".project.v1/notes", "existing")
		}
		p, err := PrepareCopy(source, dest)
		if err != nil {
			t.Fatal(err)
		}
		if dest == alias {
			if p.Conflict() != nil {
				t.Fatal("a symlink to the source parent must count as the same directory")
			}
		} else if err := p.Resolve(t.Context(), KeepBoth); err != nil {
			t.Fatal(err)
		}
		if p.Destination() != filepath.Join(dest, ".project.v1 copy") {
			t.Fatal("unexpected copy name", p.Destination())
		}
		if err := p.Run(t.Context()); err != nil {
			t.Fatal(err)
		}
		checkPasteFile(t, dest, ".project.v1 copy/notes", "incoming")
	}
}

func TestMergeDoesNotFollowLinksOrAcceptReplacedFolders(t *testing.T) {
	source := filepath.Join(t.TempDir(), "folder")
	parent := t.TempDir()
	dest := filepath.Join(parent, "folder")
	outside := t.TempDir()
	writePasteFile(t, source, "link/file", "incoming")
	writePasteFile(t, dest, "keep", "original")
	if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
		t.Fatal(err)
	}
	p, err := PrepareCopy(source, parent)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Resolve(t.Context(), MergeAll); err != nil {
		t.Fatal(err)
	}
	if c := p.Conflict(); c == nil || c.CanMerge() || c.Destination() != filepath.Join(dest, "link") {
		t.Fatal("directory versus symlink must require a separate decision", c)
	}
	if err := p.Resolve(t.Context(), KeepBoth); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dest, dest+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dest); err != nil {
		t.Fatal(err)
	}
	if err := p.Run(t.Context()); err == nil {
		t.Fatal("accepted a changed merge destination")
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Fatal("paste followed a destination symlink", entries, err)
	}
}

func TestMergeRejectsOverlappingTrees(t *testing.T) {
	parent := t.TempDir()
	source := filepath.Join(parent, "folder", "sub", "folder")
	writePasteFile(t, source, "file", "original")
	p, err := PrepareCopy(source, parent)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Resolve(t.Context(), Merge); err == nil || !strings.Contains(err.Error(), "overlapping") {
		t.Fatal("expected an overlapping merge to fail", err)
	}
	if err := p.Run(t.Context()); err == nil {
		t.Fatal("a failed review must not run")
	}
}

func TestMergeStopsAtNewConflict(t *testing.T) {
	parent := t.TempDir()
	source := filepath.Join(t.TempDir(), "folder")
	dest := filepath.Join(parent, "folder")
	writePasteFile(t, dest, "original", "existing")
	for _, name := range []string{"a", "b", "c"} {
		writePasteFile(t, source, name, "incoming")
	}
	p, err := PrepareCopy(source, parent)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Resolve(t.Context(), Merge); err != nil {
		t.Fatal(err)
	}
	writePasteFile(t, dest, "b", "created during review")
	if err := p.Run(t.Context()); err == nil || !strings.Contains(err.Error(), "1 already copied") {
		t.Fatal("expected a partial transfer report", err)
	}
	checkPasteFile(t, dest, "a", "incoming")
	checkPasteFile(t, dest, "b", "created during review")
	checkPasteFile(t, dest, "original", "existing")
	if _, err := os.Lstat(filepath.Join(dest, "c")); !os.IsNotExist(err) {
		t.Fatal("continued after a destination changed", err)
	}
}
