# Release v0.1.0 - Phase 1 Foundation + CI/Lint Baseline

## Highlights
- Initial release establishing project foundation
- Complete CI/CD pipeline with golangci-lint v2.10.1
- TUI for cron job management via Bubble Tea

## CI Hardening
- Added 4 parallel CI jobs: Test, Lint, Vet, Build
- Integrated golangci-lint with errcheck, staticcheck, govet, ineffassign, unused
- Race detector enabled in tests

## Lint/Staticcheck Cleanup
- Fixed 39 errcheck findings (deferred closes, os.Remove, database operations)
- Fixed SA1019: upgraded tea.Program.Start → Program.Run
- Fixed S1039: removed unnecessary fmt.Sprintf
- Fixed QF1012: replaced WriteString(fmt.Sprintf) with fmt.Fprintf
- Added safe helper patterns: safeClose, safeRemove, safeCloseRows

## Safety Improvements
- Proper error propagation throughout codebase
- Safe defer-close patterns for files and database rows
- os.Remove now checks os.IsNotExist to avoid masking errors
- Test files now use testify/require for proper error assertions

## Known Limitations
- No persistence layer (in-memory only in this release)
- No crontab import/export functionality
- No backup/restore features

## What's Next (Phase 1 Core)
- Implement SQLite persistence layer
- Add crontab import from system
- Add crontab export to system
- Job CRUD operations (Create, Read, Update, Delete)
- Basic job scheduling execution
