# Verification

Use the latest stable Go release and run commands from the source root. Install
both zsh and bash to exercise the complete shell integration suite. Tests for an
unavailable shell are skipped locally; CI supplies both shells.

## Automated checks

| Command | Scope |
| --- | --- |
| `make` / `make help` | Print available commands without building or installing |
| `make check` | Formatting, vet, and shuffled race-enabled application and build-tool tests |
| `make test` | Application and build-tool tests without race instrumentation |
| `make build` | Host binary and complete redistribution license files |
| `make cross-build` | Linux and macOS amd64/arm64 binaries with license files |
| `make dist` | Four preview archives, SHA-256 checksums, licenses, and curated notes |
| `make audit` | Checksums for both modules and vulnerability scans of the application and build tools |

Application tests cover browsing, parent selection, case-insensitive filtering,
hidden directories, symlinks, removed directories, cancellation, narrow views,
and display sanitization. Styled-view tests cover terminal color policy,
non-empty `NO_COLOR` (including `0`), tiny windows, scrolling with expanded help,
literal `?` filter input, and sanitization of dynamic text before styling.
Directory-creation tests cover both views, literal names with spaces/Unicode/
metacharacters, hidden entries, existing files/directories/symlinks, invalid
paths, editing and retry, cancellation, a removed parent, and logical symlink
paths. Creation prompt checks cover long names, terminal-control sanitization,
and small terminal sizes.
Empty-file creation checks cover both modes, selected folders and file parents,
logical directory symlinks, literal Unicode/metacharacter names, hidden files,
zero-byte contents, non-overwrite behavior for files and symlinks, invalid names,
cancellation, missing-parent retry, input precedence, and directory-selection
guards. Shifted ASCII keys are covered in legacy and CSI-u input.
Rename checks cover both modes, literal and hidden names, nonempty dirs, symlinks,
overwrite refusal, invalid names, replaced-source detection, protected locations,
button hit testing, cancellation, terminal sanitization, and text-input precedence.
Trash checks cover four-character prefixes, full names, exact case and
whitespace, multibyte characters, short names, blank initial input,
frozen immutable targets, refusal of replaced entries, in-flight input locking,
both views, nonempty dirs, symlinks, and refreshed focus. A fake `gio` moves fixtures
into an isolated temporary Trash dir; failures, no-op commands, missing support,
and cancellation preserve source data and require a fresh confirmation. Tests
also check platform shortcuts, ignored repeat/release events, input precedence,
button hit testing, tiny confirmation views, and literal native-command arguments.
Legacy Cmd+Backspace checks feed Ghostty/agterm's `0x15` byte through the decoder
and both browsing modes. They verify blank confirmation, mismatch rejection,
repeat safety, cancellation, input precedence, and no Ctrl+U alias on Linux.
The native macOS check and fake-CLI move checks also start with decoded shortcuts.
The standard suite never touches the user's system Trash. On macOS, opt into
native verification with `CDD_TEST_NATIVE_TRASH=1 go test -run '^TestNativeTrash$'`.
This creates disposable entries, checks their identity in Trash, and restores
only those fixtures before cleanup. It requires access to the user's Trash.
Mouse tests cover fragmented SGR and legacy reports, invalid coordinates, rendered
row and button hit testing across layouts and input modes, stable scrolling,
single/double clicks with small pointer drift, current-directory confirmation
with filtering and stale-path validation, parent navigation through logical
symlinks, wheel movement,
and file/stale-directory guards. Parent-row tests cover filtering, hidden entries,
root behavior, focus restoration, counts, and child previews. Footer checks
cover the rows used by entry actions and keyboard hints in both views.
Both modes retain one active selection column, with page navigation and stable
selection while resizing. Removed `list` preferences restore tree view.
Panes-mode tests verify default mode, a single active middle pane, file-action
guards, parent and child context, file/link colors and suffixes, directory-link
navigation, preview failures, and focus across view changes. Both views are
checked across terminal sizes, including hidden side panes in narrow panes view.
Expandable-tree tests cover mode order, nested focus across mode changes,
expansion/collapse and parent navigation, lazy logical symlinks including cycles,
ancestor-preserving filters, hidden entries, refresh with deleted selections,
nested creation, empty folders, file/stale-directory guards, mouse disclosure
controls, Enter confirmation at every depth and during filtering, scrolling,
NO_COLOR, and tiny terminals. Root tests cover home ancestry, similarly prefixed
paths, missing home, `/` fallback, automatic hidden-ancestor revelation, fixed
root navigation, and immutable starting-dir styling across focus and view changes.
Recent-place tests cover ordering, deduplication, the 50-entry limit, concurrent
saves, literal path bytes and private permissions. They exercise Tab, paging,
mouse selection and stale destinations. Layout tests check the exact fit and
one cell below it for a wide filename and a long starting path. They also cover
off-screen rows, branch expansion, collapse, filtering and full-width Tab navigation.
Preference tests cover all saved modes, missing and malformed values, restoration
after cancellation, private atomic replacement, failed mode changes, and save
errors that leave confirmation usable. Test preference files stay in temporary
directories, independently of the user's real configuration.
Preview tests cover Linux text scrolling, closing, tiny windows, sanitization,
binary/empty/large files, partial UTF-8 at the byte limit, and rejection of FIFOs.
A fake Quick Look CLI verifies literal arguments, bounded errors, output isolation,
and cancellation without opening a desktop application during automated tests.
Default-application tests cover both platform commands, literal Unicode and
metacharacter paths, Enter from preview, stale-file rejection, retained focus,
and independent directory-only confirmation guards.
Finder tests cover both modes, current/parent dirs and dir links, file/broken-link
guards, stale dirs, retained browsing state, the `f` binding, text input, macOS
visibility, and wrapped/clipped button hit areas. A fake `open` verifies the
Finder bundle identifier, literal paths, platform guards, and bounded failures
without opening desktop windows.
Clipboard tests cover both views, files/dirs and navigation rows, logical and
broken links, retained browsing state, narrow/clipped buttons, text-input
precedence, and sanitized success feedback. Fake `pbcopy`, `wl-copy`, and `xclip`
verify exact stdin bytes including Unicode, metacharacters and trailing newlines,
UTF-8 locale selection, platform/session priority, missing tools, bounded errors,
cancellation, and a forked clipboard owner retaining stderr. These checks do not
read or replace the user's real clipboard.
File paste tests cover both views, destination confirmation and cancellation,
recursive copies, symlinks, name conflicts and changed entries. On a logged-in
Mac, run `CDD_TEST_NATIVE_FILE_CLIPBOARD=1 go test -run '^TestNativeFileClipboard$' .`
to exercise AppKit file URL round trips, plain text and multiple items using
a private pasteboard.
Configuration/editor tests cover defaults, custom and disabled keys/commands,
legacy key compatibility, malformed and conflicting overrides, literal
filter/name input, dynamic help, and missing CLIs. Fake editors verify Zed,
`zeditor`, and VS Code priority, literal paths, custom quoted arguments, classic
project versus new-file-window flags, preview dispatch, bounded failures,
stale paths, and cancellation. Separate-command checks cover both views, dir/file
symlinks, independent disabling, legacy shared overrides, and per-type precedence.
Parser checks reject malformed fallback chains
and unsupported shell operators. Tests do not launch desktop applications.
Real zsh and bash subprocesses verify literal path
handling, trailing newlines, quotes, metacharacters, cancellation, partial output
on failure, and help passthrough. Separate stdout/stderr assertions verify move
notifications, escaped terminal controls, and silence on unchanged directories,
cancellation, empty selection, picker failure, and failed `cd`.

Input-decoder tests cover complete and fragmented terminal sequences, Unicode,
malformed input, and Esc timeout behavior. Extended-key tests cover both platform
shortcuts, lock modifiers, release/repeat handling, and control-key compatibility.
Enter tests cover browsing other directories, confirming the current-directory
row, and preserving filter and directory-name input modes.
For decoder changes, also run:

```sh
go test -run '^$' -fuzz FuzzDecodeKey -fuzztime=10s
```

Argument-parser tests use the previous standard-library `flag` parser as an
oracle for aliases, boolean syntax, repeated options, missing values, invalid
options, positional arguments, and `--`. The oracle is compiled only into tests.
For parser changes, also run:

```sh
go test -run '^$' -fuzz FuzzParseArgsCompatibility -fuzztime=10s
```

Error tests verify operation context, quoted directory paths, nil wrapping,
sentinel and typed causes, and failure to write the selected path.

Notice-generator tests check complete LICENSE/NOTICE/patent inputs, rejection of
missing or empty licenses, the Homebrew Go license layout, and exclusion of
development tools from application notices. `make build` inventories the four
distribution targets plus the host when different; a successful cross-compilation
is not a runtime test on that operating system or architecture.

Release-tool tests verify version-specific notes, required dates, duplicate and
missing sections, archive contents and executable permissions, SHA-256 sums,
deterministic packaging, and failure before output for missing license inputs.
Historical evidence below records the build matrix used at each stage. The
current distribution matrix contains Linux and macOS amd64/arm64.

`make audit` uses the pinned scanner in [tools/](../tools/README.md). First-time
tool downloads need access to the Go module proxy; vulnerability queries need
`vuln.go.dev`. A network error is not a clean audit result. A clean result reports
known reachable vulnerabilities only and does not establish overall safety.

## Manual terminal acceptance

Use a disposable directory tree and a real interactive terminal:

1. Run the quick start in both shells and select a child directory. Check `pwd`
   after the picker exits, then run `cdd` from the new directory.
2. Open several levels, return to a parent, and confirm the previous child remains
   selected. Select the `.` row in an empty directory.
3. Filter a Unicode name, edit the filter with Backspace, and finish editing with
   Enter or Esc before selecting or cancelling.
4. Toggle hidden directories, open a directory symlink, and remove a selected
   directory from another shell to check recovery after an error.
5. Resize the terminal while browsing. Check narrow windows and long names.
   Use a long listing to check scrolling and Page Up/Down in both modes.
   Open help with `?`, navigate with it expanded, and close it with Esc. Check
   that the selected row stays visible and the help does not cancel the picker.
   Compare dark and light terminal themes, then try `NO_COLOR=1 cdd` and confirm
   that the selection remains visible without added colors.
6. Cancel with Esc, `q`, and Ctrl+C. Confirm the working directory is unchanged,
   normal input and echo return, the cursor is visible, and mouse reporting stops.
7. Check handled termination signals and restore behavior separately from an
   uncatchable kill. Do not use a production shell for destructive process tests.
8. Click a directory to highlight it, double-click to browse it, and double-click
   `..` to return to its parent. Enter must browse other directories without
   exiting; on `.` Enter or a double-click must confirm the current directory and
   exit. In a compatible terminal, choose the highlighted directory with Cmd+Enter
   on macOS or Ctrl+Enter on Linux. Check that the shell enters that directory
   and that terminal keyboard mode is restored on exit.
   Repeat in panes view, including after scrolling and
   resizing. Check the wheel, inert side previews and blank rows, file selection
   guards, filtering, and directory-name input.
9. Press `v` once from panes view to open the expandable tree. Expand two sibling
   branches, move among their children, collapse one, and reopen it. Check Right
   and Left, single-click disclosure arrows, double-click labels, fixed home or `/`
   roots, Enter confirmation at depth, and preservation of focus through all three
   views. Filter a nested name and check its ancestors remain visible. Create a
   child under a highlighted folder, then refresh after externally removing it.
   Check the subdued starting-dir marker independently of focus, also with
   NO_COLOR and when an explicit CLI starting path differs from the launch dir.

Automated model tests do not verify visual layout or real terminal restoration.
Terminal emulators can differ in key sequences and Unicode display width.
Use [usage](usage.md) for expected controls and the shell contract.

## Local evidence, 2026-11-13

- `make check build` passed on macOS arm64 with Go 1.27.4, including vet,
  race-enabled application tests, notice-generator tests, and host packaging.
- `make cross-build` produced macOS/Linux amd64/arm64 binaries. Build metadata
  showed only `golang.org/x/term` and `golang.org/x/sys` as external application
  modules. Generated notices include both modules' license and patent text and
  the effective Go standard library license.
- Installation into a temporary prefix passed. Installed license files matched
  the generated files, the binary reported its version, and both generated shell
  functions passed shell syntax checks. No user installation was performed.
- Relative documentation links passed a local check. Actionlint 1.7.12 accepted
  the workflow; ShellCheck was unavailable and was explicitly disabled for that
  local workflow check. Hosted Actions execution was not performed.
- Both module checksum checks passed. The pinned scanner started for the
  application and the notice generator, but both scans failed on DNS access to
  `vuln.go.dev`. Neither scan is recorded as clean. The owner's earlier audit of
  the unchanged application dependencies reported no vulnerabilities.
- Earlier manual native-terminal checks in this development session verified
  real shell directory changes, navigation/filtering, cancellation, and terminal
  restoration. They were not repeated for this documentation and packaging
  change. Cross-built binaries were not runtime-tested on other platforms.

GitHub security settings, publication, and hosted CI remain unverified. These
results describe local preparation, not a release or deployment.

## Manual update workflow validation, 2026-11-13

Actionlint 1.7.12 accepted both workflow files with ShellCheck explicitly disabled;
all updater `run` blocks also passed Bash syntax checks. The actual update block
was executed in a disposable Git clone against a cached module proxy. Starting
from Go 1.26.4 directives and older runtime modules, it updated both Go directives,
runtime packages, and existing tool dependencies. A second run reported no changes.
A synthetic runtime module-path change was rejected before PR publication.

The cached-proxy fixture disabled the unavailable checksum service only for that
isolated exercise; the production workflow keeps Go's default checksum settings.
The resulting candidate passed `make check build cross-build`, including
race-enabled tests and all four platform builds. Both module checksum checks
passed under the normal environment. The vulnerability scan could not reach
`vuln.go.dev`, so a complete successful updater run was not established.

No hosted workflow, repository permission change, authenticated Git push, or PR
creation was executed. The working repository's module files were not updated
by the fixture. GitHub authentication, permission checks, and PR CI approval
behavior require the published workflow and repository settings described in
[maintenance](maintenance.md).

## Release packaging validation, 2026-11-13

`make check build dist` passed on macOS arm64 with Go 1.27.4, including vet,
race-enabled application and build-tool tests, and the three cross-builds. Release
tests covered versioned notes, invalid dates and versions, required archive files,
executable permissions, checksums, reproducibility, and missing-license failures.

All three real preview archives passed SHA-256 verification. The macOS arm64
archive was extracted and its executable reported its development version; its
generated shell function performed a real `cd` in a terminal. Linux archives were cross-built,
not runtime-tested here. Plain `make` in a directory containing only the Makefile
printed help and created no build output.

All workflow Bash blocks passed syntax checks, and actionlint accepted all three
workflows with ShellCheck disabled. Relative documentation links passed. Both
module checksum checks passed, while the vulnerability scan failed on unavailable
database DNS. No tag, hosted CI run, draft release, public release, signature, or
notarization was created. At this stage the release targets were Linux
amd64/arm64 and macOS arm64; Intel macOS packaging was added afterward.

## Interface validation, 2026-11-13

`make check build cross-build` passed on macOS arm64 with Go 1.27.4. Renderer
tests covered colored, non-colored, and unstyled output; valid UTF-8 and complete
ANSI styles when clipping; dynamic control-character sanitization; visible
selection with filters, errors, and help; and terminal sizes from 1x1 to 80x24.
Help-state tests verified that Esc closes help without cancelling, navigation
remains available, and `?` stays literal while editing a filter.

Native PTY sessions exercised the styled picker at 80x24 and 60x18, expanded help,
filtering, selection, cancellation, `NO_COLOR`, and `TERM=dumb`. A generated zsh
function selected a filtered child and changed the current shell's directory
with exit status zero, confirming that UI styles did not enter the captured path.
Cancellation returned 130 and restored the cursor and screen. This checked the
terminal protocol and interaction, not a screenshot-based review across themes.

No dependencies changed, so a new vulnerability scan was not run for this UI
change. Light/dark theme appearance, real window resizing, and Linux runtime
behavior remain manual acceptance checks. No hosted CI or publication ran.

## Intel macOS packaging validation, 2026-11-13

`make check build dist` passed on macOS arm64 with Go 1.27.4, including application
and build-tool vet/race tests, all four cross-builds, and preview packaging. All
four archives passed SHA-256 verification. The Intel macOS executable was
identified as Mach-O x86_64; Go build metadata confirmed GOOS=darwin,
GOARCH=amd64, and CGO_ENABLED=0. Its archive contains the executable with mode
0755, installation instructions, release notes, and both required license files.

The notice inventory now includes Intel macOS explicitly. No dependencies
changed. This establishes cross-compilation and packaging, not runtime testing
on an Intel Mac. Hosted CI and release publication were not performed.

## Executable size validation, 2026-11-13

Compare source at `f9a09d9` with the argument-parser and message-formatting
change, using Go 1.27.4 and the same build command for both:

```sh
GOFLAGS=-buildvcs=false make cross-build
```

The Makefile uses CGO_ENABLED=0, `-trimpath`, `-s -w`, and VERSION=dev for all
four platforms. Disabling VCS metadata keeps source-control state out of the
comparison. Sizes below are executable bytes, excluding archives and licenses.

| Platform | Before (bytes) | After (bytes) | Reduction (KiB) |
| --- | ---: | ---: | ---: |
| Linux amd64 | 1,904,800 | 1,671,328 | 228.00 |
| Linux arm64 | 1,835,168 | 1,638,560 | 192.00 |
| macOS Intel | 1,912,816 | 1,658,704 | 248.16 |
| macOS Apple Silicon | 1,841,154 | 1,601,586 | 233.95 |

The application no longer imports `fmt` or `flag` directly. `go list -deps`
still includes `fmt` through the unchanged Go terminal modules; removing direct
formatting calls and `flag` lets the linker discard additional unused code.
These are file-size measurements, not runtime-speed benchmarks.

`make check build dist` passed, including shuffled race-enabled tests, all four
cross-builds, and release packaging. All four archive checksums verified. The
parser matched `flag` in table tests and 4,174,566 fuzz executions over about
11 seconds. Error-chain tests passed for sentinel and typed causes, quoted paths,
and failed output writes. A native PTY check initialized zsh with `--init=zsh`,
ran `--hidden=false -- /tmp`, and changed the shell directory with exit status
zero. No dependency versions changed; hosted CI and publication did not run.

## Directory-change notification validation, 2026-11-13

`make check build` passed, including vet and shuffled race-enabled tests for
the application and build tools. Actual zsh and bash subprocesses verified
separate stdout/stderr, both paths in ordinary notifications, single-line escaped
output for unusual names and terminal controls, and no notification on unchanged
directories, empty selection, cancellation, picker error, or failed `cd`.

A native PTY check loaded the rebuilt binary's shell function and selected a
different directory. The notification showed the original and resulting shell
paths, the directory changed, and the function returned zero. No dependencies
changed; hosted CI and publication were not performed.

## Two-column listing validation, 2026-11-13

`make check build cross-build` passed on macOS arm64 with Go 1.27.4, including
vet, shuffled race-enabled application/tool tests, and all four target builds.
Tests covered column-major ordering, selection in either column, partial and
empty second columns, full-page navigation, filter-mode Tab handling, narrow and
short-list fallback, Unicode positioning, clipping, and terminal-control safety.
The key decoder passed 2,859,871 fuzz cases over about 11 seconds.

A native PTY session browsed 40 synthetic directories, switched columns with
Tab/Shift+Tab, advanced a full page, and selected from the right column. Resizing
from 60 to 40 cells and back automatically changed column count while retaining
selection. The zsh function changed to the selected directory and returned zero.
This verifies interaction and terminal protocol; screenshot review across themes,
Linux runtime testing, hosted CI, and publication were not performed. No new
dependencies or module-version changes were introduced.

## Tree and compact view validation, 2026-11-13

`make check build cross-build` passed on macOS arm64 with Go 1.27.4, including
vet, shuffled race-enabled application/tool tests, and four target builds.
Tests cover the default tree mode, view switching with folder focus, compact
directory-only filtering, file and symlink classification, file-action guards,
logical directory-link navigation, parent/child context, preview failures,
distinct type colors/markers, NO_COLOR, and safe clipping in both layouts.
Tree panes retain exactly one active middle row; narrow windows hide context
panes without changing mode or selection. The relocated tree renderer test also
passed in a subsequent ordinary application test run.

A native PTY check at 100 cells showed the parent/current/child panes, kept Enter
on a highlighted file inside the picker, previewed and opened a magenta directory
link, switched to the two-column directory-only view, and retained folder focus
when switching back. Narrowing to 40 cells retained the same selected entry;
expanding and choosing a directory symlink changed zsh to its logical path with
exit status zero. The fixture included ordinary files, file links, a broken link,
and 30 additional folders. These were interaction/protocol checks; screenshot
review across themes, Linux runtime testing, hosted CI, and publication were not
performed. No dependencies changed.

## Current-directory preview regression, 2026-11-13

A regression test reproduced Current entries being copied into Children at
startup, after opening a folder, returning to `.`, refreshing, and switching
views. The fix passed `make check build`, including shuffled race-enabled tests.
Renderer assertions verify a completely blank Children pane for `.` while a
concrete empty child directory retains its `(empty)` preview label. Targeted
tests passed after tightening that assertion. A native 80-cell PTY check showed
a populated child preview before navigation and a blank Children pane immediately
after entering that folder. No dependencies changed or hosted CI ran.

## Project rename validation, 2026-11-13

After renaming the source directory and both Go modules to cdd, module tidying,
`make check build dist`, and both module-checksum checks passed. All four renamed
preview archives passed SHA-256 verification and contain the `cdd` executable,
instructions, release notes, and license files. The host binary reported `cdd dev`.
Installation into a disposable prefix placed the executable and matching licenses
under the new names; no user installation was changed.

Both generated shell functions passed shell syntax checks, and the real zsh/bash
integration tests used the renamed function and helper variables. A native PTY
check loaded `cdd`, changed the shell's directory, printed the renamed move
notification, and returned zero. A search of maintained source and documentation
found no previous command/module spelling. No dependency versions changed.
The owner reported completing the GitHub repository rename; the local SSH origin
was updated accordingly. No Git push, hosted CI, or release publication ran.

## Shell informational flags regression, 2026-11-13

`make check build` passed, including formatting, vet, shuffled race-enabled
application/tool tests, and the host build. Real zsh/bash subprocesses exercise
the application's argument parser through the generated function: aliases,
explicit and repeated boolean values, help, initialization output, invalid
values, missing arguments, and unknown flags retain their output and exit codes
without changing directories. Existing filename, cancellation, and error cases
also passed. A host-binary smoke check verified version, help, and initialization
output. A native zsh PTY check confirmed that `--version=false` opens the picker,
changes to the selected directory, and exits zero. No dependencies changed;
hosted CI and release publication were not run.

## Automatic releases and Homebrew preparation, 2026-11-13

`make check build` passed with Go 1.27.4, including formatting, vet, shuffled
race-enabled application/tool tests, and the host build. Temporary Git repository
tests cover initial/patch/minor versions, numeric tag ordering, stable-tag
filtering, retry reuse, refusal of out-of-order publication, curated and
incremental notes, committed-only deterministic source archives, matching source
and formula checksums, and rejection of uncommitted automatic packaging.

An isolated committed snapshot passed automatic packaging for v0.1.0. All four
binary archives and the source archive passed SHA-256 verification. The extracted
source built without a .git directory, reported cdd v0.1.0, and generated zsh/bash
initialization that passed both shells' syntax checks. The generated formula
passed Ruby syntax checking. A disposable Homebrew copy loaded its version,
description, homepage, and MIT metadata; dependency lookup then failed because
GitHub DNS was unavailable. Full brew style/install/test/audit were not completed.

All application and bootstrap-tap workflow YAML parsed successfully, and their
shell blocks passed bash syntax checking. The bootstrap tap contains no formula;
its first published-source formula is generated by cdd's Release workflow. The
tap CI trusts only each formula being checked and runs style, source installation,
tests, and auditing on macOS. This preparation did not run hosted Actions,
create repository secrets, push branches/tags, or publish a release. Application
and tool module dependency versions are unchanged.

## Homebrew version inference correction, 2026-11-13

The owner's macOS CI log confirms source installation with Homebrew Go 1.27.4,
formula style checks, and version/help/zsh/bash initialization tests passed for
v0.1.0. Strict audit then reported the explicit version as redundant with the
source URL. The generator now omits that stanza and retains the versioned URL,
checksum, and interpolated build/test version. `make check build` passed locally,
including shuffled race-enabled application/tool tests. The corrected current
tap formula passed Ruby syntax checking. A new hosted audit was not run as part
of these local checks; dependency versions and existing release assets did not
change.

## Directory paths above columns, 2026-11-13

`make check build` passed, including formatting, vet, shuffled race-enabled
application/tool tests, and the host build. Renderer cases cover parent/current/
preview paths, logical directory links, blank preview addresses for current-row
and file selections, filesystem root, compact columns, and narrow/short windows.
Long Unicode paths and terminal-control characters remain clipped and sanitized;
existing frame-size, selection, and column-alignment checks also passed.

A native 120-column PTY check showed the parent/current paths at startup, the
highlighted child path with its preview, updated addresses after entering the
child, and a blank child address for the new current row. Returning to the parent
and switching to the compact view displayed its current path over both columns.
Highlighting a file cleared the right address. Directory selection then returned
the correct absolute path with exit status zero. No dependencies changed; hosted
CI and release publication were not run during these local checks.

## Active-pane visual emphasis, 2026-11-13

`make check build` passed, including formatting, vet, shuffled race-enabled tests,
release-tool checks, and the host build. Existing renderer tests now verify muted
pane labels without brackets or bold emphasis, a normal foreground prefix with
an accented current basename, dim side entries retaining type colors/markers,
and removal of bold current-folder emphasis from the parent pane. NO_COLOR
checks retain side dimming and entry markers without color; existing selection,
clipping, pane-path, and terminal-size checks passed.

A color-enabled native 120-column PTY check confirmed muted labels and both side
panes, a normal current path prefix with a bold cyan basename, unchanged central
selection styling, and successful absolute-directory selection. No dependency
versions changed or hosted CI/publication ran during local verification.

## Focus current before parent navigation, 2026-11-13

A regression test reproduced Left leaving the directory when a child was
highlighted. The updated handler passed `make check build`, including shuffled
race-enabled application/tool tests. Navigation cases cover Left/h/Backspace in
tree and compact modes, files, directories and directory links, clearing preview
and error state, preserving completed filters on the first press, parent focus
on the second press, selecting the current directory with Enter, second-column
selection, and logical navigation inside a directory symlink. Existing Unicode
filter Backspace and terminal-size/help tests also passed.

A native 100-column PTY check used arrow-key sequences to highlight a nested
folder, focus . with the first Left while retaining the current path, then open
the parent with the second Left and retain focus on the previous directory. The
footer changed between current and parent actions, and Enter returned the
expected directory with status zero. No dependencies changed or hosted
CI/publication ran during local verification.
