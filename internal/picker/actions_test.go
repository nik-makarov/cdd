package picker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nik-makarov/cdd/internal/platform"
)

func TestMain(m *testing.M) {
	if os.Getenv("CDD_TEST_ACTION") != "" {
		os.Exit(actionTestHelper())
	}
	os.Exit(m.Run())
}

func actionTestHelper() int {
	if os.Getenv("CDD_TEST_ACTION") == "clipboard-owner" {
		time.Sleep(time.Second)
		return 0
	}
	data, _ := json.Marshal(os.Args[1:])
	if err := os.WriteFile(os.Getenv("CDD_TEST_ACTION_ARGS"), data, 0o600); err != nil {
		return 2
	}
	fmt.Print("child stdout must not reach the selected path")
	switch os.Getenv("CDD_TEST_ACTION") {
	case "copy", "copy-fork":
		input, err := io.ReadAll(os.Stdin)
		if err != nil || os.WriteFile(os.Getenv("CDD_TEST_ACTION_ARGS")+".stdin", input, 0o600) != nil {
			return 2
		}
		if err := os.WriteFile(os.Getenv("CDD_TEST_ACTION_ARGS")+".locale", []byte(os.Getenv("LC_ALL")), 0o600); err != nil {
			return 2
		}
		if os.Getenv("CDD_TEST_ACTION") == "copy-fork" {
			child := exec.Command(os.Args[0])
			child.Env = append(os.Environ(), "CDD_TEST_ACTION=clipboard-owner")
			child.Stderr = os.Stderr
			if err := child.Start(); err != nil {
				return 2
			}
			_ = child.Process.Release()
		}
	case "trash":
		if len(os.Args) != 4 || os.Args[1] != "trash" || os.Args[2] != "--" {
			return 2
		}
		path := os.Args[3]
		if err := platform.RenameExclusive(path, filepath.Join(os.Getenv("CDD_TEST_TRASH_DIR"), filepath.Base(path))); err != nil {
			fmt.Fprint(os.Stderr, err)
			return 1
		}
	case "fail":
		fmt.Fprint(os.Stderr, strings.Repeat("diagnostic ", 1000))
		return 1
	case "wait":
		time.Sleep(time.Hour)
	}
	return 0
}

func fakeActionCLI(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(executable, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("CDD_TEST_ACTION", "ok")
	capture := filepath.Join(dir, "args.json")
	t.Setenv("CDD_TEST_ACTION_ARGS", capture)
	return capture
}

func TestQuickLookCommandPreservesLiteralPath(t *testing.T) {
	capture := fakeActionCLI(t, "qlmanage")
	path := filepath.Join(t.TempDir(), "-quote' $() `literal`; file")
	if err := os.WriteFile(path, []byte("text"), 0o600); err != nil {
		t.Fatal(err)
	}
	action := externalAction{kind: "preview", path: path}
	if err := runExternalAction(t.Context(), action, "darwin"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	var args []string
	if err := json.Unmarshal(data, &args); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(args, []string{"-p", path}) {
		t.Fatalf("arguments changed: %q", args)
	}
	t.Setenv("CDD_TEST_ACTION", "fail")
	if err := runExternalAction(t.Context(), action, "darwin"); err == nil || len(err.Error()) > 4300 {
		t.Fatal("failure diagnostics must be bounded")
	}
	t.Setenv("CDD_TEST_ACTION", "wait")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := runExternalAction(ctx, action, "darwin"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation not propagated: %v", err)
	}
}
