package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Command builds the executable and literal arguments for a native action on an absolute path.
func Command(goos, kind, path string) (string, []string, error) {
	switch kind {
	case "copy":
		return clipboardCommand(goos)
	case "copy-entry":
		if goos == "darwin" {
			return "/usr/bin/osascript", []string{"-l", "JavaScript", "-e", fileClipboardScript, "--", "write", path}, nil
		}
	case "preview":
		if goos == "darwin" {
			return "qlmanage", []string{"-p", path}, nil
		}
	case "finder":
		if goos == "darwin" {
			return "open", []string{"-b", "com.apple.finder", path}, nil
		}
	case "open":
		switch goos {
		case "darwin":
			return "open", []string{path}, nil
		case "linux":
			return "xdg-open", []string{path}, nil
		}
	case "trash":
		return trashCommand(goos, path)
	}
	return "", nil, errors.New("Unsupported file action")
}

func clipboardCommand(platform string) (string, []string, error) {
	switch platform {
	case "darwin":
		return "pbcopy", nil, nil
	case "linux":
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if _, err := exec.LookPath("wl-copy"); err == nil {
				return "wl-copy", []string{"--type", "text/plain;charset=utf-8"}, nil
			}
		}
		if os.Getenv("DISPLAY") != "" {
			if _, err := exec.LookPath("xclip"); err == nil {
				return "xclip", []string{"-selection", "clipboard", "-in"}, nil
			}
		}
		return "", nil, errors.New("Clipboard unavailable: use wl-copy (wl-clipboard) in Wayland or xclip in X11")
	default:
		return "", nil, errors.New("Clipboard is unavailable on this platform")
	}
}

// Pass paths as arguments, never interpolate them into JavaScript. Foundation
// moves the entry to the system Trash without involving Finder automation.
const macTrashScript = `ObjC.import("Foundation");
function run(args) {
    if (args.length !== 1) throw Error("Expected one Trash target");
    var url = $.NSURL.fileURLWithPath(args[0]);
    if (!$.NSFileManager.defaultManager.trashItemAtURLResultingItemURLError(url, null, null)) {
        throw Error("Could not move the entry to Trash; check permissions and volume support");
    }
}`

func trashCommand(platform, path string) (string, []string, error) {
	switch platform {
	case "darwin":
		return "/usr/bin/osascript", []string{"-l", "JavaScript", "-e", macTrashScript, "--", path}, nil
	case "linux":
		program, err := exec.LookPath("gio")
		if err != nil {
			return "", nil, errors.New("Trash is unavailable: install gio (GLib); nothing was deleted")
		}
		return program, []string{"trash", "--", path}, nil
	default:
		return "", nil, errors.New("System Trash is unavailable on this platform")
	}
}

// Limit diagnostics and keep child output away from the terminal protocol and
// selected-path stdout. The command is invoked directly, never through a shell.
type actionOutput struct{ text []byte }

func (b *actionOutput) Write(p []byte) (int, error) {
	b.text = append(b.text, p[:min(len(p), 4096-len(b.text))]...)
	return len(p), nil
}

func RunCommand(ctx context.Context, cmd *exec.Cmd, clipboardOwner bool) error {
	var output actionOutput
	cmd.Stderr = &output
	cmd.WaitDelay = 500 * time.Millisecond
	err := cmd.Run()
	// Linux clipboard owners can retain stderr after a successful parent exit.
	if err == nil || clipboardOwner && errors.Is(err, exec.ErrWaitDelay) && ctx.Err() == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if detail := strings.TrimSpace(string(output.text)); detail != "" {
		return fmt.Errorf("%s: %w: %s", cmd.Args[0], err, detail)
	}
	return fmt.Errorf("%s: %w", cmd.Args[0], err)
}
