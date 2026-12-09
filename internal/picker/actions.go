package picker

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nik-makarov/cdd/internal/platform"
	"github.com/nik-makarov/cdd/internal/settings"
)

type externalAction struct {
	kind    string
	path    string
	command string
	target  *entryMutation
	paste   *platform.CopyPlan
	choice  platform.PasteChoice
}

func regularFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("This action requires a regular file")
	}
	return nil
}

func actionCommand(action externalAction, goos string) (string, []string, error) {
	if !filepath.IsAbs(action.path) {
		return "", nil, errors.New("File actions require an absolute path")
	}
	if action.kind == "editor" {
		return settings.EditorCommand(action.command, action.path)
	}
	return platform.Command(goos, action.kind, action.path)
}

func runExternalAction(ctx context.Context, action externalAction, goos string) error {
	if action.kind == "paste-entry" && goos == "darwin" && action.paste != nil {
		return action.paste.Run(ctx)
	}
	program, args, err := actionCommand(action, goos)
	if err != nil {
		return err
	}
	if program == "" {
		return nil
	}
	if err := validateActionPath(action); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, program, args...)
	if action.kind == "copy" {
		cmd.Stdin = strings.NewReader(action.path)
		if goos == "darwin" {
			// pbcopy otherwise interprets UTF-8 paths using the caller's locale.
			cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
		}
	}
	if err := platform.RunCommand(ctx, cmd, action.kind == "copy" && goos == "linux"); err != nil {
		return err
	}
	if action.kind == "trash" {
		info, err := os.Lstat(action.path)
		if err == nil && os.SameFile(action.target.info, info) {
			return errors.New("Trash command left the entry in place; nothing was deleted")
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return wrapError("check trashed entry", err)
		}
	}
	return nil
}

func validateActionPath(action externalAction) error {
	if action.kind == "copy-entry" {
		_, err := platform.CopySourceInfo(action.path)
		return err
	}
	if action.kind == "copy" {
		// Copy the logical path, including a broken symlink, without opening it.
		return nil
	}
	if action.kind == "trash" {
		if action.target == nil || !action.target.busy || action.target.kind != "trash" ||
			action.path != action.target.resolved || !action.target.trashConfirmed() {
			return errors.New("Trash requires a matching name confirmation")
		}
		return action.target.validate()
	}
	if action.kind == "finder" {
		info, err := os.Stat(action.path)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return errors.New("Finder requires a dir")
		}
		return nil
	}
	if action.kind != "editor" {
		return regularFile(action.path)
	}
	info, err := os.Stat(action.path)
	if err != nil {
		return err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return errors.New("Editor requires a dir or regular file")
	}
	return nil
}

func (m browser) selectedEditorCommand() string {
	if len(m.visible) == 0 {
		return ""
	}
	if m.visible[m.cursor].isDir() {
		return strings.TrimSpace(m.config.EditorDirCommand)
	}
	return strings.TrimSpace(m.config.EditorFileCommand)
}

func (m *browser) openInEditor() {
	action := externalAction{kind: "editor", path: m.focusedPath(), command: m.selectedEditorCommand()}
	program, _, err := settings.EditorCommand(action.command, action.path)
	if err != nil {
		m.message = err.Error()
		return
	}
	if program == "" {
		return
	}
	if err := validateActionPath(action); err != nil {
		m.message = err.Error()
		return
	}
	m.message = ""
	m.action = action
}

func (m *browser) openFile() {
	path := m.focusedPath()
	if err := regularFile(path); err != nil {
		m.message = err.Error()
		return
	}
	m.message = ""
	m.action = externalAction{kind: "open", path: path}
}

func (m *browser) openInFinder(platform string) {
	if platform != "darwin" || len(m.visible) == 0 || !m.visible[m.cursor].isDir() {
		return
	}
	action := externalAction{kind: "finder", path: m.focusedPath()}
	if err := validateActionPath(action); err != nil {
		m.message = err.Error()
		return
	}
	m.message, m.action = "", action
}
