# Third-party notices

Redistribute `LICENSE` and `THIRD_PARTY_LICENSES.txt` with each standalone
executable. The [MIT license](LICENSE) covers cdd. Dependencies and the Go
standard library retain their upstream licenses.

`make notices`, `make build` and `make cross-build` generate
`bin/THIRD_PARTY_LICENSES.txt` and copy the project license to `bin/LICENSE`.
The generator inventories application dependencies for Linux and macOS on amd64
and arm64, plus the build host if different. It includes module names, versions,
complete upstream license, notice and patent files when present, and the Go
standard library license. Missing or empty primary licenses fail the build.
Test-only and development-tool dependencies are excluded.

`make dist` includes both files in every binary archive. `make install` puts
them under `$(PREFIX)/share/licenses/cdd` by default. Override `LICENSEDIR` to
change that location.

Regenerate and review the notices after changes to runtime dependencies, the Go
toolchain or build targets. Review module replacements before packaging.
