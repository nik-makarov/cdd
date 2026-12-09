# Verification

Run commands from the source root with the latest stable Go release. Install
both zsh and bash to exercise shell integration locally. The suite skips a
shell if its executable is missing.

## Automated checks

| Command | What it checks or produces |
| --- | --- |
| `make check build` | Formatting, vet, shuffled race-enabled application and build-tool tests, host binary and licenses |
| `make test` | Application and build-tool tests without race instrumentation |
| `make cross-build` | Linux and macOS binaries for amd64 and arm64 |
| `make dist` | Four preview archives with notes, licenses and SHA-256 checksums |
| `make audit` | Module integrity and known reachable vulnerabilities in the application and build tools |

Run `make check build` before committing code. Run `make audit` when
dependencies change. The pinned scanner needs access to `vuln.go.dev` and
may need the Go module proxy. Record a failed request as an incomplete audit.
Cross-compiling verifies the build only.

| Area | Cases covered |
| --- | --- |
| Navigation and rendering | Parent and current rows, hidden entries, logical symlink cycles, stale selections, tree filters, clipping, styling and focus after switching views or resizing |
| Input | Fragmented and malformed key and mouse reports, Esc timing, double-clicks, paging, literal paste and text entry, button clicks at rendered coordinates |
| Creation, rename and Trash | Existing and replaced entries, nonempty directories, broken links, protected ancestors, cancellation, exact Unicode confirmation and retry after failure |
| Open, preview and clipboard | Regular-file checks, FIFO rejection, binary and truncated previews, literal command arguments and stdin, command failure, cancellation and retained focus |
| File paste | Same-directory and cross-directory naming, full destination confirmation, individual and bulk conflict choices, cancellation before writing, directory and symlink copies, and changed paths |
| Settings and history | Editor CLI order and compatibility, malformed settings, atomic preferences, 50-entry limit, deduplication, concurrent saves and stale recent paths |
| Shell contract | Real bash and zsh processes, option handling, literal paths including trailing newlines, exit codes, stream separation and cancellation |
| Build tools | License inputs and exclusions, release notes, archive contents and modes, checksums, deterministic source, tag ordering and retry behavior |

For input-decoder or argument-parser changes, run the corresponding fuzz target.

```sh
go test ./internal/picker -run '^$' -fuzz FuzzDecodeKey -fuzztime=10s
go test ./internal/cli -run '^$' -fuzz FuzzParseArgsCompatibility -fuzztime=10s
```

The default suite uses temporary directories and stand-in desktop commands.
On macOS, the first optional check below moves disposable entries to the system
Trash, verifies their identity and restores them. It requires access to Trash.
The second uses a private pasteboard and requires a logged-in pasteboard server.

```sh
CDD_TEST_NATIVE_TRASH=1 go test ./internal/picker -run '^TestNativeTrash$'
CDD_TEST_NATIVE_FILE_CLIPBOARD=1 go test ./internal/platform -run '^TestNativeFileClipboard$'
```

## Manual terminal acceptance

Use a disposable directory with a child folder, a hidden entry, a directory
symlink and a long Unicode name. Run in an interactive terminal with the
[shell function loaded](usage.md#run-without-installing).

1. In bash and zsh, choose a child and check `pwd`. Cancel another run with Esc,
   `q` or Ctrl+C. The directory should stay put and the shell should regain
   normal echo, cursor, keyboard and mouse behavior. Use a disposable shell
   when checking cleanup after a handled termination signal.
2. In the tree, expand two branches, collapse and reopen one, then filter for a
   nested name. Its ancestors should remain visible. Enter chooses the
   highlighted directory. Check the starting-directory marker with an explicit
   start argument. Remove a selected child from another shell and refresh.
3. In panes, open a child, check that `.` has a blank Children pane, then press
   Left twice to return to its parent with the child highlighted. Double-click
   `.` to confirm. Check the modified Enter shortcut in your terminal.
4. Switch views, show hidden entries, follow a directory symlink and open a
   recent place. Check the selected logical path after each operation.
5. Resize a long listing, page through it and click before and after scrolling.
   Try wide names, expanded help, light and dark themes and `NO_COLOR=1 cdd`.
   The selected row should remain visible. Esc should close help before exiting.

## Local evidence, 2026-11-13

The [development journal](development-journal.md) records individual changes
and their verification. The following results belong to the builds tested on
that date.

- **Build and packaging.** On macOS arm64 with Go 1.27.4, vet, race-enabled
  tests and host packaging passed. After Intel macOS support landed, all four
  binary archives verified against SHA-256. The Intel executable was Mach-O
  x86_64 with `CGO_ENABLED=0`. The host executable ran from its archive and
  from a temporary installation prefix. Linux and Intel macOS binaries were
  cross-built only.
- **Terminal.** Native PTY sessions exercised selection, cancellation, shell
  notifications, logical symlinks, filters, narrow layouts, hidden side panes,
  color controls and parent navigation. Bash and zsh subprocesses verified
  output streams and literal filenames. These checks exercised terminal
  interaction. Theme appearance still needs inspection in a real terminal.
- **Updater and audit.** A disposable checkout with a cached module proxy
  updated both modules, produced no changes on a second run and rejected a
  changed runtime module path. Module checksum checks passed. DNS prevented
  vulnerability scans from reaching `vuln.go.dev`. Actionlint 1.7.12 accepted
  the workflows with ShellCheck disabled, and workflow shell blocks passed
  Bash syntax checks.
- **Automatic packaging and Homebrew.** A committed v0.1.0 snapshot produced
  four binary archives and a source archive with verified checksums. Extracted
  source built without `.git`. The generated formula passed Ruby syntax checks.
  GitHub DNS blocked local Homebrew dependency lookup. The owner's macOS CI
  log showed installation, style and formula tests passed, followed by a strict
  audit finding for a redundant version. The corrected formula passed Ruby
  syntax checking locally. That check did not rerun the hosted audit.

## Executable size validation, 2026-11-13

The argument-parser and formatting change was compared with `f9a09d9` on Go
1.27.4. Both builds used `GOFLAGS=-buildvcs=false make cross-build` with
`CGO_ENABLED=0`, `-trimpath`, `-s -w` and `VERSION=dev`. Sizes exclude archives
and licenses.

| Platform | Before (bytes) | After (bytes) | Reduction (KiB) |
| --- | ---: | ---: | ---: |
| Linux amd64 | 1,904,800 | 1,671,328 | 228.00 |
| Linux arm64 | 1,835,168 | 1,638,560 | 192.00 |
| macOS Intel | 1,912,816 | 1,658,704 | 248.16 |
| macOS Apple Silicon | 1,841,154 | 1,601,586 | 233.95 |

The argument parser matched the `flag` oracle in 4,174,566 fuzz executions.
A separate key-decoder run completed 2,859,871 cases. Each ran for about
11 seconds.
