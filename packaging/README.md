# cdd

From the extracted archive, load the shell function and start the picker.

```sh
eval "$(./cdd --init zsh)"
cdd
```

For bash use `--init bash`. In the default tree, use Up/Down to highlight
a directory, Right/Left to expand or collapse it, and Enter to choose it.
In panes view, Enter browses a directory and Enter on `.` chooses it.
Press `v` to switch views, `/` to filter, `?` for controls or Esc to cancel.

For future shells, move the binary to a permanent location and add its
initialization line with that path to `~/.zshrc` or `~/.bashrc`. Rerun the line
if you move the binary.

Keep `LICENSE` and `THIRD_PARTY_LICENSES.txt` with the executable.
See `RELEASE_NOTES.md` for this version. [Full documentation](https://github.com/nik-makarov/cdd)
