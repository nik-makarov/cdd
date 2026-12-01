# Development tools

This [module](go.mod) pins `golang.org/x/vuln/cmd/govulncheck` with a Go
`tool` directive. From the repository root, `make audit` verifies both modules
and scans the application and build tools. The scanner uses the Go vulnerability
database and the module cache. Tool dependencies stay outside the runtime module
and license inventory.

| Command | Output |
| --- | --- |
| `make notices` | [notices/](notices/) collects runtime LICENSE, NOTICE and patent files into `bin/THIRD_PARTY_LICENSES.txt`. See [redistribution requirements](../THIRD_PARTY_NOTICES.md) |
| `make dist` | [release/](release/) packages binary archives, release notes, licenses and SHA-256 checksums. See [release previews](../docs/releases.md#local-previews) for automatic version, source and formula generation |

Both build tools use only the standard library. Use the [dependency update
workflow](../docs/maintenance.md) to update Go and both modules. To update
only the scanner, substitute a reviewed version for `VERSION`.

```sh
cd tools
go get -tool golang.org/x/vuln/cmd/govulncheck@VERSION
go mod tidy
```

Review `tools/go.mod`, `tools/go.sum` and transitive changes, then run
`make check build` and `make audit` from the repository root.
