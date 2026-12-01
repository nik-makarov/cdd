# Releases

## Automatic versions

The [Release workflow](../.github/workflows/release.yml) publishes the final
commit of each eligible push to `main` after Linux and macOS CI and the
vulnerability audit pass. Pushes that change only Markdown or files under
`docs/` skip the workflow. Those changes ship with the next eligible push.

The first release uses the base in [VERSION](../VERSION), initially `v0.1.0`.
Later releases increment the highest stable tag's patch version. Raise `VERSION`
to set a higher floor for a new minor or major series. CI owns the tags.
Use a major release for incompatible shell, argument, stdout or exit-code changes.

Publication runs are queued. The previous release must be an ancestor of the
commit being published. Retry the latest run to finish publication or tap
delivery. An older commit cannot supersede a newer release.

## Supported archives

Each release includes four binary archives named `cdd_vX.Y.Z_<os>_<arch>.tar.gz`.

| System | OS field | Architectures |
| --- | --- | --- |
| Linux | `linux` | `amd64`, `arm64` |
| macOS | `darwin` | `amd64` (Intel), `arm64` (Apple Silicon) |

Each binary archive includes `cdd`, standalone instructions, release notes,
`LICENSE` and `THIRD_PARTY_LICENSES.txt`. Releases also include a deterministic
archive of the committed source, `SHA256SUMS` for all five archives, and the
`cdd.rb` Homebrew formula. The binary archives are unsigned and unnotarized.
Homebrew verifies the source archive checksum and builds with Go.

## Use an archive

Download the matching binary archive and `SHA256SUMS` from the same
[GitHub release](https://github.com/nik-makarov/cdd/releases). Substitute the
release version and platform below. Compare the digest with its entry in
`SHA256SUMS` before extracting into an empty directory.

```sh
shasum -a 256 cdd_vX.Y.Z_linux_amd64.tar.gz
tar -xzf cdd_vX.Y.Z_linux_amd64.tar.gz
eval "$(./cdd --init zsh)"
cdd
```

For bash use `--init bash`. For persistent setup move the executable to its
permanent location before adding shell initialization. [Installation](usage.md#installation)

## Homebrew

Users can follow the [Homebrew quick start](../README.md#install-with-homebrew).
Existing shells should rerun initialization after `brew upgrade cdd` because the
function records the binary's absolute path.

### Initial setup

1. Create the `main` branch of `nik-makarov/homebrew-tap`. Its bootstrap checks
   run before the first formula exists.
2. Store a fine-grained token as the `HOMEBREW_TAP_TOKEN` Actions secret in
   `nik-makarov/cdd`. Restrict it to the tap repository with **Contents: read
   and write**. Set an expiry date and rotate it before expiry.
3. Allow the release workflow to create cdd tags and releases with its built-in
   `GITHUB_TOKEN`. Tap branch rules must allow the tap credential to update
   `Formula/cdd.rb` on `main`.
4. After an eligible push to cdd, check the Release run and the tap's macOS
   style, installation and formula tests.

### Publication and recovery

The workflow checks tap credentials, chooses or reuses a version, builds the
assets and verifies the checksums. It tags the checked commit and uploads to
a draft before publishing. It then downloads the published formula and commits
it to the tap. If the tap update fails, fix access or branch rules and rerun
the latest Release job. The retry reuses the published formula and preserves
existing assets. A conflicting tap push fails without forcing history.

## Release notes

The first release uses `## Unreleased` from [CHANGELOG.md](../CHANGELOG.md).
Later releases list commit subjects since the previous stable tag with a
comparison link. To override automatic notes, add one nonempty section with
the exact version and actual release date, for example
`## v0.2.0 - 2026-11-13`. Duplicate, undated or empty matching sections fail
packaging. GitHub Releases holds the full version history.

## Local previews

```sh
make dist
```

The default produces four binary archives in `dist/dev/` with Unreleased notes.
For a curated version, add the matching dated changelog section and run
`make dist VERSION=vX.Y.Z`. To include source, formula and automatic notes,
run the following in a clean committed checkout.

```sh
version="$(go -C tools run ./release -root .. -next-version)"
make dist VERSION="$version" RELEASE_FLAGS=-automatic
```

Both commands write local files. Publication belongs to GitHub Actions.
