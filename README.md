# cdd

Browse directories in your terminal and `cd` into the one you choose. cdd runs
on macOS and Linux with zsh or bash.

## Install with Homebrew

```sh
brew install nik-makarov/tap/cdd
```

Add this line to `~/.zshrc`, then open a new shell or run the line once in your
current shell. For bash, use `--init bash` in `~/.bashrc`.

```sh
eval "$("$(brew --prefix)/bin/cdd" --init zsh)"
```

The line defines the shell function that changes your working directory.
You can also [use a prebuilt archive](docs/releases.md#use-an-archive) or
[install from source](docs/usage.md#installation).

## Usage

```sh
cdd                  # Start here
cdd ~/projects       # Start in another directory
cdd --hidden /tmp    # Include hidden entries
```

In the default **tree** view, use Up/Down to highlight a directory, Right/Left
to expand or collapse it, and Enter to change directory. In **panes** view,
Enter opens a directory for browsing. Press Enter on `.` to choose it.

| Key | Action |
| --- | --- |
| `v` | Switch between tree and panes |
| `/` | Filter names in the current listing or expanded tree |
| Tab (tree) | Open recent places. Enter reveals one in the tree |
| `n` / Shift+N | Create a directory / empty file |
| Space / Enter on a file | Preview / open in its default application |
| `z` | Open the selection in your [configured editor](docs/configuration.md) |
| `?` / Esc | Show controls / close the current prompt or cancel browsing |

The [usage guide](docs/usage.md) covers mouse controls, renaming, Trash,
clipboard actions, Finder, and the shell's output and exit codes.

## Project documentation

- [Contributing](CONTRIBUTING.md) and [verification](docs/testing.md)
- [Architecture](docs/architecture.md) and [development tools](tools/README.md)
- [Dependency updates](docs/maintenance.md) and [release procedure](docs/releases.md)
- [Changelog](CHANGELOG.md), [development journal](docs/development-journal.md), and [planned work](TODO.md)
- [Security reporting](SECURITY.md), [MIT license](LICENSE), and [third-party notices](THIRD_PARTY_NOTICES.md)
