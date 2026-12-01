package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ReadView returns the saved view name, defaulting to tree.
func ReadView(path string) string {
	data, err := os.ReadFile(path)
	if err == nil && strings.TrimSpace(string(data)) == "panes" {
		return "panes"
	}
	return "tree"
}

// WriteView atomically stores a view name for the next session.
func WriteView(path, mode string) error {
	if mode != "panes" && mode != "tree" {
		return errors.New("unknown view mode")
	}
	return writeStateFile(path, mode+"\n")
}

func writeStateFile(path, value string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(value)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
