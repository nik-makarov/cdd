# Changelog

## Unreleased

### Added

- Browse a lazy directory tree rooted at home or `/`. Use arrows or the mouse
  to expand branches, `/` to filter expanded names with their ancestors, and
  `.` to show hidden entries. `From:` marks the shell's launch directory.
  The `[/ Root]` button or `\` reveals the filesystem root.
- Switch between tree and panes with `v` while retaining focus. Panes shows
  paths above the parent, current and child listings. Click a visible path
  component in either view to browse there.
- Press Tab in the tree for the last 50 distinct destinations. Enter or a
  double-click reveals one in the tree. Long paths wrap in the full-width
  list. A sidebar preview appears when the tree fits.
- Choose a directory in zsh or bash with Enter in tree view, or with Cmd+Enter
  on macOS and Ctrl+Enter on Linux in compatible terminals. Follow directory
  symlinks by their logical paths. A directory change prints escaped old and
  new paths to stderr. Cancellation leaves the shell in place.
- Create a directory with `n` or an empty file with Shift+N. Rename an entry
  with `r` or **Rename**. Creation and renaming refuse to overwrite entries.
- Move an entry to recoverable Trash with Cmd+Backspace on macOS,
  Ctrl+Backspace on Linux, or **Delete**. Type the first four characters of its
  name or the full name. Short names require the full name. Linux requires `gio`.
- Copy an absolute path with `y` or **Copy Path**. Linux uses `wl-copy` on
  Wayland or `xclip` on X11. On macOS, use `f` to open a directory in Finder
  or Cmd+C/V to copy and paste a file or folder between cdd and Finder. Paste
  asks for confirmation of the full destination.
- Preview files with Space using Quick Look on macOS or a bounded text viewer
  on Linux. Enter opens a file in its default application and keeps cdd open.
- Open a directory or file with an installed editor CLI using `z`. The defaults
  try Zed, then VS Code. Configure `editor_dir_command`, `editor_file_command`
  and `keys.open_in_editor` independently. Legacy `editor_command` and
  `keys.open_in_zed` still work.
- Open controls with `?` and disable added colors with `NO_COLOR`. A full-row
  marker identifies the selection in either mode.
- Install from the `nik-makarov/tap` Homebrew tap or a binary archive for
  Linux and macOS on amd64 or arm64. Eligible pushes to `main` publish a
  versioned release and update the tap after checks pass.

### Changed

- Pasting in the source directory adds a copy suffix. Pasting elsewhere keeps
  the original name and lets you resolve conflicts before copying. Merge matching
  folders individually or together, keep both entries, skip one or all conflicts,
  or cancel the paste.
- Tree replaces compact list as the default view. Successful view switches
  persist even after cancellation. An old `list` preference opens tree.
- Scrolling centers the tree selection where space allows. Expanding a folder
  places it at the top. A clicked row stays under the pointer for the 400 ms
  double-click interval.
- In panes, Enter or a double-click on `.` confirms the current directory.
  On other directories it browses. Left, `h` or Backspace focuses **Back to
  parent** before opening it on a second press.
- Folder names omit trailing slashes. The current row reads `(current dir)`.
  A bold basename marks the active path. Files and side panes use dim text
  while symlinks retain their markers and colors.
- Removed the four-row **Change Dir** button and made **Delete** compact.
- Opening a directory in the editor reuses an open project when possible.
  Individual files open in new windows.
- The command, shell function, archives and Go modules now use `cdd` and the
  repository path `github.com/nik-makarov/cdd`. A smaller argument parser
  preserves flag syntax and shell behavior.
- Pushes limited to Markdown or `docs/` ship with the next eligible release.

### Fixed

- The first Backspace in Rename removes only the last character of the old name.
- Accept Ghostty/agterm's legacy Cmd+Backspace encoding on macOS while still
  requiring typed Trash confirmation.
- Support existing bash/zsh functions after a binary upgrade. Direct
  interactive launches show setup instructions when integration is missing.
- Pass through informational flags such as `--version=true` without attempting
  to change directories.
- Infer the Homebrew formula version from the source archive URL for strict audit.
- Keep the Children pane blank on the `.` row, including after entering a folder.
