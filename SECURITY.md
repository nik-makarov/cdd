# Security

Report vulnerabilities affecting `main` through [GitHub private vulnerability
reporting](https://github.com/nik-makarov/cdd/security/advisories/new). If the
form is unavailable, open a public issue asking for a private contact channel.
Keep vulnerability details and private filesystem data out of the issue.

In the private report, include the revision, OS, shell, terminal emulator
and reproduction steps with synthetic paths.

Maintainers must enable private vulnerability reporting in repository settings.
CI runs `make audit` on pull requests, eligible `main` releases and a weekly
schedule. [Verification](docs/testing.md)
