# Configuration

Override the [embedded defaults](../internal/settings/default.json) in your user
configuration directory.

| System | File |
| --- | --- |
| macOS | `~/Library/Application Support/cdd/config.json` |
| Linux | `$XDG_CONFIG_HOME/cdd/config.json` or `~/.config/cdd/config.json` |

Restart cdd to load changes. Missing settings use the defaults. Malformed JSON,
unknown keys, invalid commands or conflicting shortcuts show an error and use
defaults for that run. cdd leaves the configuration file untouched.

## Editor commands

The default `z` binding opens the highlighted entry with the first installed
CLI in its command list. Directory symlinks use the directory command and file
symlinks use the file command.

```json
{
  "editor_dir_command": "zed --classic || zeditor --classic || code --new-window",
  "editor_file_command": "zed --new || zeditor --new || code --new-window"
}
```

The directory defaults reuse an open project or open a new project window.
Files open individually in a new window. Zed's `--classic` behavior was
verified with version 1.28.1. If no CLI is installed the binding does nothing.
If the selected CLI fails, cdd reports its error and stops.
[Zed CLI](https://zed.dev/docs/reference/cli) · [VS Code CLI](https://code.visualstudio.com/docs/configure/command-line)

Use an executable on `PATH` or a quoted absolute path. Commands accept arguments,
single or double quotes, backslash escapes and `||` alternatives. For example,
`code --new-window --profile 'Work Profile'` selects a VS Code profile.
cdd appends `--` and the absolute path as a literal argument. Omit path
placeholders. Pipes, redirects, shell aliases and variable expansion are unsupported.

Set a command to `""` to disable it for that entry type. The legacy
`editor_command` sets both commands. Explicit directory and file settings take
precedence regardless of JSON field order.

## Editor shortcut

To use `e` and open files in VS Code while keeping the default directory
command, put both overrides in one object.

```json
{
  "keys": {"open_in_editor": "e"},
  "editor_file_command": "code --new-window"
}
```

Choose one ASCII letter or `""` to disable the binding. Reserved keys are
`f`, `h`, `j`, `k`, `l`, `q`, `n`, `N`, `r`, `v` and `y`. The key stays literal
during text entry. `keys.open_in_editor` overrides the legacy `keys.open_in_zed`.
