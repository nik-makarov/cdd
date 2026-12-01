package platform

import (
	"slices"
	"strings"
	"testing"
)

func TestTrashCommandArguments(t *testing.T) {
	path := "/tmp/-\u754c ' $() `literal`; file"
	program, args, err := Command("darwin", "trash", path)
	if err != nil || program != "/usr/bin/osascript" || !slices.Equal(args, []string{"-l", "JavaScript", "-e", macTrashScript, "--", path}) || strings.Contains(macTrashScript, path) {
		t.Fatal("macOS must use a fixed Trash script with one literal path argument")
	}
	if _, _, err := Command("unsupported", "trash", path); err == nil {
		t.Fatal("unsupported platforms must fail without deletion")
	}
}
