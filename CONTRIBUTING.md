# Contributing

For a bug report, include the affected revision, OS, shell, terminal emulator,
Go version and steps to reproduce. Replace private names and paths in terminal
output. Report vulnerabilities through the [private reporting channel](SECURITY.md).

## Development

Use the latest stable Go release. [go.mod](go.mod) sets the minimum. Install
bash and zsh for the shell integration tests.

```sh
make fmt
make check build
```

Run `make audit` for dependency changes and `make cross-build` for packaging
or platform changes. The [verification guide](docs/testing.md) lists fuzz
targets, native macOS tests and manual terminal checks.

Keep changes within the [project scope](AGENTS.md). Preserve terminal
restoration, cancellation and the shell's handling of literal paths and stdout.
Cover changed behavior with tests. Write repository text in English and use
Go Unicode escapes for non-ASCII test fixtures.

## Dependencies

Prefer the standard library. A new dependency requires a concrete use case,
verified maintainers, a compatible license and review of its transitive
dependencies. Pin versions and checksums in the appropriate module. Keep
development tools in [tools/](tools/README.md). For runtime changes, run
`make notices` and review the [redistribution inventory](THIRD_PARTY_NOTICES.md).

## Commits and documentation

Use concise imperative English subjects without Conventional Commits prefixes.
Keep unrelated changes separate. Automatic release notes use commit subjects.

Append a [development journal](docs/development-journal.md) entry for each
lasting change in the same commit. Include the actual UTC timestamp
(`YYYY-MM-DDTHH:MM:SSZ`), affected paths and what you verified. Preserve
earlier entries. For documentation changes, check links and command examples.

Record user-facing changes under Unreleased in the [changelog](CHANGELOG.md).
Use dated version sections for curated releases. Markdown- and docs-only pushes
skip publication. [Release procedure](docs/releases.md)

Contributions use the project's [MIT license](LICENSE).
