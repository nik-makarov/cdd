# Usage

## Run without installing

Build the binary and load its shell function from the source checkout.

```sh
make build
eval "$(./bin/cdd --init zsh)"
cdd
```

Use `--init bash` for bash. This defines a function in the current shell.
If you run the binary directly in a terminal, it prints setup instructions.
`--help`, `--version` and `--init` work before setup.

## Options

```sh
cdd                         # Start in the current directory
cdd ~/projects              # Start in another directory
cdd --hidden /tmp           # Include hidden entries
cdd -- --directory-name     # A starting path beginning with a dash
cdd --help
cdd --version
```

Place options before the starting directory. Only directories and links to
directories can become shell destinations.

## Controls

| Key or gesture | Tree | Panes |
| --- | --- | --- |
| Up/Down, `k`/`j`, mouse wheel | Move through visible rows | Move in the middle list |
| Right, `l` | Expand a folder, then focus its first child | Open the highlighted directory |
| Left, `h`, Backspace | Collapse a folder, otherwise focus its parent | Focus `..`, then open it on the next press |
| Enter on a directory | Choose it and exit | Open it. Enter on `.` chooses the current directory |
| Enter on a file | Open in its default application | Same |
| Click / double-click a directory | Highlight / toggle expansion. Clicking the arrow also toggles it | Highlight / open. Double-clicking `.` confirms |
| `/` | Filter expanded branches by name | Filter the current directory by name |
| Tab / Shift+Tab | Switch between tree and recent places | No action |

Cmd+Enter on macOS or Ctrl+Enter on Linux chooses the highlighted directory in
either view. Modified keys require a compatible terminal. If it intercepts the
shortcut, use plain Enter in the tree, or open the directory and press Enter on
`.` in panes. [Keyboard protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/)

| Key | Both views |
| --- | --- |
| Home / End, Page Up / Down | Jump to the first or last row, or move one page |
| `v` | Switch views and keep the selected path in view |
| `.` / `~` / Ctrl+R | Toggle hidden entries / go home / refresh |
| `?` | Toggle help. Esc closes help |
| Esc, `q`, Ctrl+C, Ctrl+D | Cancel browsing. Ctrl+C and Ctrl+D also exit during text input |

Filters ignore case. Press `/` again to start a fresh query. Backspace edits
it and Esc finishes editing while keeping the filter. In panes, Enter also
finishes editing. In the tree, Enter acts on the highlighted result. Letters
and `?` are literal while editing. Finish input before invoking a file action.

## Tree, panes and recent places

**Tree** starts at home if it contains the browsing location, otherwise at `/`.
The `From:` header and `(starting dir)` mark the shell's launch directory,
even with a different starting argument. Press `\` or click `[/ Root]` to browse
from `/` for the rest of the session. Expanding reads one level, including
through directory symlinks. Collapsing retains branch state. Ctrl+R refreshes
expanded branches and focuses the nearest visible ancestor if a selection
disappears.

The tree filter keeps matches and their ancestors, including hidden ancestors
needed to show the starting or browsing directory. Unopened branches are outside
the search. Expanding or collapsing a folder clears the filter. Expansion places
the folder at the top of the tree. Scrolling centers the selection when space
allows. A click holds the row under the pointer for the 400 ms double-click
interval.

**Panes** shows the parent on the left, the current directory in the middle and
the selected directory's children on the right. Only the middle list accepts
selection. Narrow windows hide the side panes. The `..` row comes first except
at the filesystem root. The `.` row is initially selected. Both survive filtering
and leave the children preview blank. Opening `..` highlights the directory you
just left.

**Recent places** keeps the last 50 distinct confirmed directories, newest first.
Tab opens the list at full width. Long paths wrap, and Page Up/Down scroll paths
taller than the screen. Enter, modified Enter or a double-click reveals the
directory in the tree. Press Enter there to change directory. A missing path
leaves you in the list. Browsing and cancelling leave its order intact. A
sidebar preview appears when the expanded tree fits with 30 cells left for
history. Clicking or scrolling over the preview opens the list.

Click a visible directory name in a header path to browse there. `~` goes
home, `/` goes to the filesystem root, and a clipped ellipsis has no action.
Symlinks carry `@`, broken or inaccessible links `@!`. Use `NO_COLOR=1 cdd` to
disable added colors. `TERM=dumb` removes styling. The picker still requires an
interactive ANSI-compatible terminal.

The [configuration directory](configuration.md) holds `recent-dirs` and
`last-view`. Remove the first file to clear history or the second to reset the
view. Switching views saves the choice even if you later cancel. Missing,
unreadable or obsolete preferences (including `list`) select tree. If the tree
cannot load at startup, cdd reports the error and keeps panes. Filters, hidden
entries and expanded branches last for the session.

## Create or rename an entry

| Key | Operation | Location |
| --- | --- | --- |
| `n` | Create a directory | Current directory in panes. Highlighted directory or file's parent in the tree |
| Shift+N | Create an empty file | Highlighted directory or file's parent in either view |
| `r` / Rename | Rename the highlighted entry | Same parent directory |

Enter applies the name. Esc cancels input. Use one literal name. Spaces, Unicode
and shell metacharacters are allowed. Empty names, `.`, `..`, `/` and NUL are
invalid. Creation and rename refuse to overwrite an existing entry, including a
broken symlink. On error you can edit the name and retry. On success cdd focuses
the entry and shows hidden names when needed. Cancelling the picker afterward
leaves the change on disk. New files use mode `0644` subject to the process umask.

Rename starts with the old name. Type to replace it, or press Backspace to
remove its last character and continue editing. Renaming a symlink changes the
link itself. Rename and Trash protect navigation rows, the browsing and launch
directories, and their ancestors. Both reject a target replaced while the
prompt was open.

## Move a file or dir to Trash

Press Cmd+Backspace on macOS, Ctrl+Backspace on Linux, or click **Delete**.
The confirmation field starts empty. Type the first four Unicode code points
of the basename, matching case and spaces, then press Enter. The exact full
name also works. Type `repo` for `report.txt` or `log` for `log`. Short names
require the full name. Esc cancels. Names containing control characters or
invalid UTF-8 cannot be confirmed.

A folder moves with its contents. Moving a symlink leaves its target in place.
Linux requires `gio` from GLib and a volume that supports Trash. If the move
fails, cdd reports the error and requires fresh confirmation. There is no
permanent deletion fallback. Restore a completed move from the system Trash.

On Mac keyboards the shortcut is Cmd+Delete (backward delete). Ghostty and
agterm can send the same byte for Cmd+Backspace and Ctrl+U. Either then opens
the confirmation prompt on macOS. The distinct kitty Ctrl+U report is ignored.

## Open and preview

| Key | Action |
| --- | --- |
| Space on a file | Quick Look on macOS, built-in text preview on Linux |
| Enter on a file | Open with `open` on macOS or `xdg-open` on Linux |
| `z` by default | Open a folder as an editor project or a file in its own window. See [editor configuration](configuration.md) |
| `f` / Finder (macOS) | Open the highlighted directory in Finder, including a directory symlink or a navigation row |

File actions keep the picker open. The Linux viewer displays up to 256 KiB,
shows a size for binary files and rejects special files such as FIFOs. Scroll
with arrows, the wheel, Home/End or Page Up/Down. Esc or Space closes it. Enter
or the configured editor key opens the file. Close the Quick Look window or
press Space again in cdd to stop a macOS preview.

## Copy a path

Press `y` or click **Copy Path** to copy the highlighted absolute path as plain
text, including a symlink's own path. cdd sends the path bytes without adding
a newline or shell quoting. macOS uses `pbcopy`. On Linux install `wl-copy` for
Wayland or `xclip` for X11. A headless session has no supported clipboard.

## Copy and paste a file or folder on macOS

1. Highlight a file or folder and press Cmd+C or click **Copy**. You can also
   copy one local item in Finder and paste it in cdd, or vice versa.
2. Highlight the destination directory and press Cmd+V or click **Paste**.
   Highlighting a file uses its parent. In panes, `.` uses the current directory.
3. In the source directory, cdd suggests a free name such as `report copy.txt`
   or `report copy 2.txt`. In another directory, it uses the original name.
   If that name is taken, click a choice or press its key.
4. Review the full **Paste to** path and any **Keep both at** paths. Up/Down
   scrolls the list. Enter starts copying. Esc cancels the entire review
   before anything is written.

| Conflict action | Effect |
| --- | --- |
| Merge (`m`) | Combine the two folders. Review each conflicting entry inside. |
| Merge all (Shift+M) | Merge all remaining matching folders in this paste. File and symlink conflicts still need a decision. |
| Keep both (`k`) | Give the incoming file, folder or link a free copy name. |
| Skip (`s`) | Leave this entry and its subtree out of the copy. |
| Skip all (Shift+S) | Skip this and all remaining conflicting entries. Copy entries whose names are free. |
| Cancel (Esc) | Discard all choices for this paste. |

Existing files keep their contents. Symlinks are copied as links. If a path
becomes occupied during the transfer, copying stops and completed entries
remain in place.

If your terminal intercepts Cmd+C/V, use the buttons. Terminals with custom
mappings can send `ESC [ 99 ; 9 u` or `ESC [ 118 ; 9 u` respectively, without
the spaces.

## Installation

See [Homebrew setup](../README.md#install-with-homebrew) or [use a prebuilt
archive](releases.md#use-an-archive). To build from source, use Make and the
latest stable Go release compatible with [go.mod](../go.mod).

```sh
git clone https://github.com/nik-makarov/cdd.git
cd cdd
make install
eval "$("$HOME/.local/bin/cdd" --init zsh)"
```

`PREFIX` defaults to `$HOME/.local`. Override `BINDIR` (default `$(PREFIX)/bin`)
or `LICENSEDIR` (default `$(PREFIX)/share/licenses/cdd`) independently.
Add the `eval` line to `~/.zshrc`, or `$ZDOTDIR/.zshrc` if set. For bash use
`--init bash` in `~/.bashrc`. Rerun the line after moving or upgrading the
binary. The function records its absolute path.

For a Go installation, run the following from any directory.

```sh
go install github.com/nik-makarov/cdd@latest
eval "$("$(go env GOPATH)/bin/cdd" --init zsh)"
```

If `GOBIN` is set, use that directory for the binary. When redistributing it,
generate the [license notices](../THIRD_PARTY_NOTICES.md) from the matching source.

## Shell integration contract

The binary writes only the chosen absolute path to stdout, with no trailing
newline. The generated function passes it as one literal argument to
`builtin cd --`. Quotes, shell metacharacters and trailing newlines are
preserved. A successful change prints `cdd: /old/path -> /new/path` to stderr
with both paths shell-escaped. Choosing the current directory produces no move
notification. If `cd` fails, the function returns the shell's error.

The function sets `CDD_SHELL_INTEGRATION=1` for the binary only. Older functions
that capture stdout through a pipe also work. Load the function with `eval`
instead of exporting the marker. Informational output passes through the
function. Help, errors and the interactive UI use stderr or the terminal, with
`/dev/tty` as a fallback for interaction.

| Exit code | Meaning |
| --- | --- |
| 0 | Directory selected or informational command succeeded |
| 1 | Runtime error |
| 2 | Invalid arguments |
| 130 | Cancelled, with empty stdout |
