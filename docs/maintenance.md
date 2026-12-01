# Dependency updates

## Run an update

In GitHub Actions, select **Update dependencies → Run workflow** on the default
branch. You need repository write access. If an update PR is already open, the
run links to it. If all versions are current, the run stops.

The [workflow](../.github/workflows/update-dependencies.yml) selects the latest
stable Go, sets both modules' `go` directives to that version and updates
application and tool dependencies and checksums. A changed runtime module path
requires manual review. Major module-path migrations are separate changes.
`GOTOOLCHAIN=local` makes an incompatible requirement fail the run.

On Ubuntu, the candidate runs `make check build cross-build` and `make audit`.
If they pass and versions changed, the workflow records a UTC journal entry and
opens **Update Go and dependencies** on a new branch. Weekly Dependabot updates
cover GitHub Actions separately.

## GitHub setup

Keep the workflow on the default branch. Enable **Settings → Actions → General
→ Workflow permissions → Allow GitHub Actions to create and approve pull
requests**. Organization policy may require an administrator. The updater uses
the built-in `GITHUB_TOKEN` with `contents: write` and `pull-requests: write`.

Approve the PR's ordinary Linux and macOS CI if prompted. Set required checks
through branch protection. [Manual workflows](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow) · [Actions permissions](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository)

## Review an update

Check the selected Go release, both module graphs and checksums, changes to
licenses and the updater and PR checks. A scanner finding or network failure
requires follow-up. Merging an eligible update into `main` triggers the
[release workflow](releases.md). For a manual update, use the same module
commands, checks and journal entry as the updater.
