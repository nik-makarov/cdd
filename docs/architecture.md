# Architecture

cdd is a single Go application package. The shell function changes the parent
shell's directory. The binary owns the terminal, file actions and directory
selection. Its only persistent browsing state is the last view and up to 50
confirmed destinations.

## Application

| Code | Responsibility |
| --- | --- |
| [cli.go](../cli.go), [shell.go](../shell.go) | Parse arguments, choose the UI terminal, return a path and an exit status |
| [terminal.go](../terminal.go), [keyboard.go](../keyboard.go), [mouse.go](../mouse.go), [bracketed_paste.go](../bracketed_paste.go) | Decode input, dispatch events, redraw and restore terminal state |
| [browser.go](../browser.go), [entry.go](../entry.go) | Open directories, classify entries, filter, create and select |
| [tree.go](../tree.go), [outline.go](../outline.go) | Three-pane listing and expandable tree |
| [view.go](../view.go), [breadcrumb.go](../breadcrumb.go), [entry_buttons.go](../entry_buttons.go) | Render styled text and map screen positions to actions |
| [preferences.go](../preferences.go), [recent.go](../recent.go), [recent_view.go](../recent_view.go) | Store view and history, map wrapped history rows to entries |
| [actions.go](../actions.go), [config.go](../config.go), [editor.go](../editor.go), [preview.go](../preview.go) | Validate and launch external commands, load editor bindings, preview a file |
| [mutation.go](../mutation.go), [mutation_view.go](../mutation_view.go), [trash.go](../trash.go) | Capture targets, validate rename or Trash confirmation, refresh focus |
| [clipboard.go](../clipboard.go), [file_clipboard.go](../file_clipboard.go), [paste.go](../paste.go), [entry_copy.go](../entry_copy.go) | Copy path text or a macOS file URL, confirm the destination and install the copy |

## Directory state

Entries retain their logical paths when cdd checks symlink targets for directory
status. Panes caches the current directory, its parent and the highlighted
directory's immediate children. Only the middle list owns the cursor. Synthetic
`.` and `..` rows bypass filtering and never populate the child preview.

The tree caches each loaded branch's immediate entries and expansion flag by
logical path. Entering tree view loads the ancestors needed to reveal the
browsing location and launch directory. Expanding or refreshing reads
directories. Rendering and filtering use the cache. A symlink to an ancestor
loads one level per explicit expansion.

The flattened tree records each row's parent index, indentation and unclipped
width. Filtering keeps ancestors of matches. Paging and mouse hit testing use
the same visible rows. The widest row and `From:` header determine whether
the recent-places sidebar fits. The full-width history maps wrapped display
rows back to path indices and keeps its own cursor and scroll position.

`last-view` stores `tree` or `panes` under `os.UserConfigDir`. Each successful
switch atomically replaces it using a private temporary file. An unreadable or
unknown preference defaults to tree. A tree initialization error leaves panes
available. `recent-dirs` stores NUL-delimited paths. Concurrent sessions take a
file lock, merge the latest selection and atomically replace the history file.
Filters and expansion state stay in memory.

## Terminal and shell

The argument parser accepts the previous `flag` syntax. Compatibility tests use
`flag` as an oracle. Contextual errors implement `Unwrap`. On selection the
binary writes the original path bytes to stdout. The shell function appends a
sentinel inside command substitution to preserve trailing newlines, then passes
the path to `builtin cd --`. [Shell contract](usage.md#shell-integration-contract)

A bounded `poll` wait lets the raw terminal loop service input, resize signals,
action completion and cancellation. The decoder handles fragmented UTF-8,
CSI/SS3 keys and mouse reports. A timeout distinguishes standalone Esc from an
escape sequence. Modified Enter and Backspace use kitty key reports. On macOS,
the legacy `0x15` byte also opens Trash confirmation. Bracketed pastes never
replay pasted text as browsing commands. [Kitty keyboard protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/)

Mouse hit testing uses rendered pane widths, rows and scroll offsets. A tree
click holds the row under the pointer for 400 ms. A second click must hit the
same path and row, with at most two cells of horizontal drift. Normal exit,
cancellation and handled termination signals restore the terminal, pop the
keyboard mode and disable mouse reporting. [Terminal mouse reports](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html#h2-Mouse-Tracking)

The renderer sanitizes dynamic text and clips to terminal cells before adding
trusted ANSI styles. It reserves the last column to avoid wrapping. Box drawing
and UI arrows take one cell. Most other non-ASCII runes budget two cells, which
can leave spare space. Styles follow the UI terminal even when stdout is piped.
[Appearance and color controls](usage.md#tree-panes-and-recent-places)

## File actions

Browsing reads directory entries and metadata. Only an explicit preview or
confirmed copy reads file contents. On Linux, preview opens nonblocking,
checks the opened file is regular and displays up to 256 KiB of text. On macOS
it launches `qlmanage -p`. The action runner passes paths as literal arguments,
discards child stdout, bounds stderr and joins the child during cleanup. Editor
launch tries the first installed CLI for the selected entry's type and appends
`--` and the absolute path. [Editor configuration](configuration.md)

Creation takes a single child name. Directories use `os.Mkdir` and empty files
use `O_CREATE|O_EXCL`. Rename and Trash resolve the parent, `Lstat` the entry
and recheck its identity before acting. This preserves the final symlink and
protects the browsing and launch directories and their ancestors. Rename uses
`RENAME_EXCL` on macOS and `RENAME_NOREPLACE` on Linux.

Trash freezes the target while the initially empty confirmation field is open.
The worker checks the captured identity and typed prefix or full basename
again before calling Foundation on macOS or `gio trash --` on Linux. Failure
clears the confirmation for retry. Both backends use recoverable Trash only.
[Foundation Trash API](https://developer.apple.com/documentation/foundation/filemanager/trashitem(at:resultingitemurl:)) · [GLib Trash API](https://gnome.pages.gitlab.gnome.org/gtk/gio/method.File.trash.html)

Copy Path sends the logical path as literal stdin with no newline. On Linux
the clipboard owner can inherit stderr after the helper exits. Only Linux
path-copy actions accept `exec.ErrWaitDelay` after a successful exit.
[Wayland helper](https://github.com/bugaevc/wl-clipboard/blob/master/src/wl-copy.c) · [X11 helper](https://github.com/astrand/xclip/blob/master/xclip.c)

macOS file paste accepts one local `public.file-url` item. It snapshots the
source and destination directory identities. After confirmation, `/bin/cp -pPR`
copies into a private staging directory on the destination volume. An exclusive
rename installs the completed copy at the displayed path.
[NSPasteboard](https://developer.apple.com/documentation/appkit/nspasteboard)

## Dependencies

The application uses `golang.org/x/term` for terminal size and raw mode and
`golang.org/x/sys` for platform calls including `poll` and exclusive rename.
[Development tools](../tools/README.md) have a separate module. The notice
generator inventories runtime licenses and the release packager builds four
archives. GitHub Actions publishes eligible pushes to `main` after CI passes.
[Release procedure](releases.md)
