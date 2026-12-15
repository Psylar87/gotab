# Working on gotab

Follow the guiding principles and commit conventions in `CONTRIBUTING.md`.
Native cron owns scheduling. Preserve the user's original crontab text and
require explicit confirmation before installation.

- Use fake crontab backends and temporary data directories for tests. Never
  run integration tests against the developer's real crontab.
- Keep each commit focused and buildable. Include regression tests with
  fixes and update `README.md` and `CHANGELOG.md` for user-facing changes.
- Before integration, run `go test -race ./...`, `go vet ./...`,
  `golangci-lint run ./...`, `go build ./...` and `git diff --check`.
- Review the staged diff. Exclude personal files, binaries and real job data.
- Use local feature branches and fast-forward merges for solo development.
  Ask before pushing, tagging releases or rewriting published history.
