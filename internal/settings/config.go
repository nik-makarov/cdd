// Package settings loads cdd's configuration and stores navigation preferences.
package settings

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed default.json
var defaultConfigJSON []byte

// Config contains the editor commands and key binding.
type Config struct {
	EditorDirCommand  string `json:"editor_dir_command"`
	EditorFileCommand string `json:"editor_file_command"`
	Keys              struct {
		OpenInEditor string `json:"open_in_editor"`
	} `json:"keys"`
}

// Default returns the configuration shipped with cdd.
func Default() Config {
	var config Config
	if err := json.Unmarshal(defaultConfigJSON, &config); err != nil {
		panic("invalid embedded default configuration: " + err.Error())
	}
	return config
}

// Path returns the named file under the user's cdd configuration directory.
func Path(name string) string {
	dir, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "cdd", name)
}

// Read applies user overrides, returning the defaults if the file is invalid.
func Read(path string) (Config, error) {
	defaults := Default()
	if path == "" {
		return defaults, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, err
	}
	if !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
		return defaults, errors.New("Config must be a JSON object")
	}
	var overrides struct {
		EditorCommand     *string `json:"editor_command"`
		EditorDirCommand  *string `json:"editor_dir_command"`
		EditorFileCommand *string `json:"editor_file_command"`
		Keys              struct {
			OpenInEditor *string `json:"open_in_editor"`
			OpenInZed    *string `json:"open_in_zed"`
		} `json:"keys"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&overrides); err != nil {
		return defaults, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return defaults, errors.New("Config must contain one JSON object")
	}
	config := defaults
	if overrides.EditorCommand != nil {
		config.EditorDirCommand = *overrides.EditorCommand
		config.EditorFileCommand = *overrides.EditorCommand
	}
	if overrides.EditorDirCommand != nil {
		config.EditorDirCommand = *overrides.EditorDirCommand
	}
	if overrides.EditorFileCommand != nil {
		config.EditorFileCommand = *overrides.EditorFileCommand
	}
	if overrides.Keys.OpenInZed != nil {
		config.Keys.OpenInEditor = *overrides.Keys.OpenInZed
	}
	if overrides.Keys.OpenInEditor != nil {
		config.Keys.OpenInEditor = *overrides.Keys.OpenInEditor
	}
	if _, err := parseEditorCommand(config.EditorDirCommand); err != nil {
		return defaults, fmt.Errorf("editor_dir_command: %w", err)
	}
	if _, err := parseEditorCommand(config.EditorFileCommand); err != nil {
		return defaults, fmt.Errorf("editor_file_command: %w", err)
	}
	key := config.Keys.OpenInEditor
	if key != "" {
		if len(key) != 1 || !((key[0] >= 'a' && key[0] <= 'z') || (key[0] >= 'A' && key[0] <= 'Z')) {
			return defaults, errors.New("keys.open_in_editor must be one ASCII letter, or empty to disable")
		}
		if strings.Contains("fhjklqnNrvy", key) {
			return defaults, fmt.Errorf("keys.open_in_editor conflicts with built-in key %q", key)
		}
	}
	return config, nil
}
