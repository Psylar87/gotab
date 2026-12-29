# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Use Terminal Native automatically on 16-color terminals without changing
  the saved theme. Press `t` to see the active and preferred themes.

### Fixed

- Keep Catppuccin Latte error text readable in 256-color terminals by
  using a dark red fallback. The TrueColor palette is unchanged.

## 0.3.0 — 2026-12-27

### Added

- Show offline What's New highlights once after upgrading. Press `w` to
  revisit them, or disable automatic popups in the window or `config.toml`.
- Customize PATH in New Job and Edit Job. Copy inherited directories or
  start empty, add or import directories, and review changes before
  returning to the form. Restore inheritance with `R` in Job PATH Manager.
  Undoing an unsaved override keeps schedule-only edits free of extra comments.
- Keep dashboard content within 88 columns and show inherited, custom or
  unverified PATH in the selected job's details.
  Press `e` to compare custom and inherited paths in Job Environment.
  Ordinary edits preserve recognized overrides. Unverified overrides keep
  the full command visible.
- Check custom PATH directories when resuming a job or changing an active
  job's command or schedule. Show warnings in Pending Changes and stop
  installation if the checks change during a save.
- Choose Reboot in the job editor for `@reboot` schedules. New Custom
  schedules start empty and accept typing immediately, with examples
  and a live preview.
- Press `p` to manage native cron PATH declarations, add directories
  manually or import selected terminal directories, and review affected
  jobs before staging. Saving rechecks the edited paths and requires
  confirmation.
- Press `t` on the dashboard to preview and save one of nine themes:
  four Catppuccin variants, Tokyo Night, Dracula, Nord,
  Gruvbox Dark and Terminal Native. Catppuccin Mocha remains the default.
  Set `GOTAB_THEME` to try a theme for one session.
- On first launch, gotab creates a private `config.toml` in `GOTAB_HOME`
  (default `~/.gotab`). Saving preferences preserves comments and formatting.
- Set the default frequency and time for new jobs and choose a time zone
  for next-run previews.
- Customize how often gotab checks for changes made outside the app.

### Fixed

- Keep the dashboard and other panels on a consistent background after
  styled text. Mocha uses a lighter gray fallback on 256-color terminals.

### Changed

- Pending Changes separates PATH and job counts, shows job status
  transitions, and keeps PATH warnings visible before saving.
- New Job and Edit Job group details, schedule controls and a live preview
  with the next run and scheduling time zone. The editor adapts to narrow
  terminals and shows validation errors inline.
- Dashboard shortcuts now fit on one line, with Logs beside Run when
  space allows. Press `?` for a grouped,
  read-only reference that scrolls in short terminals.
- Building from source now requires Go 1.26 or newer after updating
  `golang.org/x/sys` to v0.51.0.

## 0.2.2 — 2026-12-20

### Changed

- Job Logs shows the job name, result, local start time, duration and
  available exit code. Long lines wrap and the output scrolls.
- New manual runs keep execution details separate from raw output.
  Existing v0.2.1 logs remain readable without conversion.

## 0.2.1 — 2026-12-19

### Fixed

- Startup now secures user-owned default directories left at `0755` by
  earlier builds. Explicit `GOTAB_HOME` paths retain their permissions,
  and startup errors explain how to resolve unsafe directory settings.

## 0.2.0 — 2026-12-19

First public release. Prebuilt binaries and SHA-256 checksums are available
for macOS and Linux on AMD64 and ARM64.

### Security
- Filter terminal control characters from displayed job data and logs.
  Block actions when the terminal is too small to display the current panel.
- Require private storage for backups and logs, reject unsafe log files,
  prevent overlapping manual runs of a job and bound log reads.

### Added
- Third-party license notices in macOS and Linux release archives.
- `gotab --help` and `gotab --version` work without opening the editor.
- Pending job counts and markers on the dashboard, with a scrollable `u`
  review showing edits and deletions before saving. Reverted edits restore
  the original crontab text and clear their markers.
- Background checks for external crontab edits and removal, with persistent
  warnings, confirmed reloads and a second conflict check after backup.
- Time zone labels and next-run previews using the system clock or scoped
  `CRON_TZ` settings, with `GOTAB_CRON_TZ` to override preview behavior.
- A read-only job environment view (`e`) that distinguishes declarations,
  expected defaults and detected local settings, checks Homebrew command
  paths, and hides custom values by default.
- Interactive schedule presets, live previews, and a custom expression editor.
- Native crontab snapshots before installing changes and on manual request.
- A responsive dashboard with job details, status indicators, and shortcut help.

### Changed
- Load jobs directly from the user's crontab. Edits stay in memory until
  explicitly saved; `i` now reloads the installed crontab.
- Store job names and paused state in comments compatible with `crontab -e`.
- Use `GOTAB_HOME` as the sole directory override for backups and logs.

### Fixed
- Preserve comments, environment declarations, whitespace and unrecognized
  lines when editing jobs. Refuse to overwrite detected external changes.
- Preserve stderr and report failed manual runs.

## 0.1.0 — Development milestone

This initial Bubble Tea snapshot preceded the first public release.

### Development
- Split CI into test, lint, vet and build jobs, with race detection and
  golangci-lint v2.10.1 (errcheck, staticcheck, govet, ineffassign and unused).
- Addressed 39 errcheck findings, including deferred closes and file
  removal. Added helpers for safe cleanup and handled missing files explicitly.
- Switched from Bubble Tea's deprecated `Program.Start` to `Program.Run`
  (SA1019), removed redundant formatting (S1039) and used `fmt.Fprintf`
  for direct writes (QF1012). Adopted `testify/require` in tests.

### Added
- Job list view displaying all cron jobs
- Add new cron jobs with name, command, and schedule
- Edit existing jobs
- Delete jobs with confirmation
- Pause/resume jobs
- Run jobs on demand
- Import from existing system crontab
- Save to system crontab with backup
- Automatic rollback on failure
- Cron schedule validation with human-readable preview
- Job execution logging
- Keyboard navigation
- Help overlay with shortcuts
