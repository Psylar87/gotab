# Working on gotab

See `CONTRIBUTING.md` for design principles, commit conventions and releases.
Native cron owns scheduling. Preserve untouched crontab text byte for byte
and require explicit confirmation before installation.

- Use fake crontab backends and temporary data directories for tests and
  previews. `GOTAB_HOME` alone still allows access to the real crontab.
- Keep each commit focused and buildable. Include regression tests with
  fixes and update `README.md` and `CHANGELOG.md` for user-facing changes.
- Before integration, run `go test -race ./...`, `go vet ./...`,
  `golangci-lint run ./...`, `go build ./...` and `git diff --check`.
- Review the staged diff. Exclude personal files, binaries and real job data.
- Use local feature branches and fast-forward merges for solo development.
  Ask before pushing, tagging releases or rewriting published history.
