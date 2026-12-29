# Contributing to gotab

Thank you for your interest in contributing to gotab!

## Guiding principles

Apply these rules to every change:

1. Never silently discard a user's crontab entries.
2. Never modify the system crontab without explicit confirmation.
3. Never require a background service.
4. Remain compatible with conventional `crontab -e`.
5. Uninstalling gotab must not stop active scheduled jobs.

Use isolated backends for tests. Verify that untouched content survives edits
byte for byte, including unsupported syntax and manually disabled jobs.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/gotab.git`
3. Create a feature branch: `git switch -c feat/my-feature`

## Development Setup

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Run linter
golangci-lint run

# Build
go build -o gotab ./cmd/gotab
```

CI runs race tests and short crontab preservation and PATH parsing fuzz tests on macOS and
Linux. It also cross-compiles the CLI for both OSes on amd64 and arm64.
For longer local fuzzing and a 2,000-job performance baseline, run:

```bash
go test ./internal/cron -run '^$' -fuzz '^FuzzDocumentRoundTrip$' -fuzztime=1m
go test ./internal/pathlist -run '^$' -fuzz '^FuzzParse$' -fuzztime=1m
go test ./internal/cron -run '^$' -bench '^BenchmarkLargeDocument$' -benchmem
```

The system-backend tests put a fake `crontab` alone on `PATH` and write
tables and backups under temporary directories.

Use `internal/pathlist.Parse` for manual input with an explicit home directory.
Use `pathlist.Check` on the ordered absolute directories after edits. Keep
existing crontab text separate: never normalize existing declarations on load.
`Check` reports warnings and duplicate positions without removing entries. Its
result is a PATH value, not a quoted shell argument. Recheck before installation
because directory permissions and symlinks can change.

For per-job PATH work, resolve `JobPathContext` at the job's position.
`CustomCommand` prepares a preview without running a shell. Cron interprets
`%` before shell quoting, so keep it out of generated prefixes and preserve
the entire original command, including any stdin payload. The export runs
after shell startup and changes initial shell state (for example `$?`).
The command can still override PATH itself. Never infer ownership from an
`export` prefix alone. Test shell behavior only with fixed fictional commands
and an isolated environment.

`PreviewJobPath` renders a single entry without staging it. Its `# gotab-path: v1`
comment immediately precedes the job ID header. The checksum covers the ID,
a NUL separator and the full prefixed command, including cron input. It detects
accidental edits and cannot establish authorship. Keep ambiguous entries intact. Restoring
inheritance retains the ID header so existing logs remain associated.

## Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Ensure `go vet` passes
- Add tests for new features

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/). Give each
commit one purpose, keep it buildable, and explain significant decisions in
the body. Use an imperative subject with an optional scope:
- `feat: add job pause/resume functionality`
- `fix: validate cron schedule before saving`
- `docs: update keyboard shortcuts in README`

## Integration

For solo development, a pull request is optional. Run the checks in
`AGENTS.md` on the feature branch, then switch to `main` and run
`git merge --ff-only <branch>`. If Git reports divergence, inspect both
histories before proceeding. Push completed milestones and tag reviewed
releases using semantic versions.

For contributions through a pull request:

1. Update documentation if needed
2. Add tests for new functionality
3. Ensure all tests pass
4. Update CHANGELOG.md if applicable
5. Submit PR with clear description

## Dependency updates

Dependabot checks Go modules and GitHub Actions on Mondays. It groups minor
and patch updates by ecosystem and proposes major updates separately.
Review each pull request and keep external actions pinned to full commit SHAs.

For Go updates, check out the proposed changes locally and run
`go run ./scripts/notices --check`. If the notices changed, regenerate
them with `go run ./scripts/notices`, review the diff and include it in
the update before merging. CI checks the notices even on Dependabot PRs.

## Release packaging

Update `internal/release/highlights.toml` with the version (without `v`),
title and up to six brief user-facing highlights. Check the proposed tag with
`GOTAB_RELEASE_TAG=vX.Y.Z go test -count=1 ./internal/release`. The release
workflow repeats this check before publishing.

After changing dependencies or release targets, run `go run ./scripts/notices`
from the repository root. Review and commit `THIRD_PARTY_NOTICES.md`.
The generator reads Go's license and module-level license files for the four
release targets. Check new dependencies for additional notices in subdirectories
or generated data. Keep the targets in sync with `.goreleaser.yaml` and review
`scripts/Unicode.txt` against <https://www.unicode.org/license.txt> when
updating Unicode data. Keep `scripts/themes.txt` in sync with the palette
sources and their licenses. CI runs `go run ./scripts/notices --check`.

Use GoReleaser 2.20.6 to match the release workflow. On macOS, Homebrew
provides the `goreleaser` formula. To test packaging without a tag or upload:

```bash
goreleaser check
goreleaser release --snapshot --clean
(cd dist && shasum -a 256 -c checksums.txt)
```

`--clean` replaces the contents of `dist/`. Expect four `.tar.gz` archives
for macOS (`darwin`) and Linux on amd64 and arm64. Each contains `gotab`,
`README.md`, `LICENSE` and `THIRD_PARTY_NOTICES.md`. Extract the archive
for your machine into an empty directory and run `./gotab --version` and
`./gotab --help` there.
Before the first tag, snapshot versions start with `v0.0.0-snapshot-`.

**Publishing:** Add the release notes to [docs/releases](docs/releases/)
using the exact tag as the filename, including the `v` (for example,
`docs/releases/v0.3.0.md`). Remove “Draft” from the title, confirm the
changelog date matches the planned release date, and wait for CI to pass
on the exact commit on `main`.
Only push a new stable `vX.Y.Z` tag with explicit release approval.
That push triggers publication to GitHub Releases using the notes for
that tag. Branch pushes and prerelease tags do not publish. Homebrew
distribution is separate.

## Reporting Issues

Please include:
- gotab version (`gotab --version`)
- Go version (`go version`) if built from source
- Operating system
- Steps to reproduce
- Expected vs actual behavior

Use fictional jobs and redact sensitive output. Report vulnerabilities
privately as described in the [security policy](SECURITY.md).
