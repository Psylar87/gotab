<p align="center">
  <img src="assets/gotablogo.png" alt="gotab logo" />
</p>


## Overview

gotab provides a friendly terminal interface for managing your crontab. It offers a safer alternative to editing the plain text crontab file directly, with features like:
- Visual job management (add, edit, delete, pause, resume)
- Load the current user's crontab automatically
- Back up the installed crontab before saving changes
- View logs from manual runs
- Validate schedules and preview the next run

## Installation

```bash
go install github.com/Psylar87/gotab/cmd/gotab@latest
```

Or clone and build:
```bash
git clone https://github.com/Psylar87/gotab.git
cd gotab
go build -o gotab ./cmd/gotab
```

## Usage

```bash
gotab
```

Run `gotab --help` for a quick guide or `gotab --version` to check the
installed build. Both work without a `crontab` command or a terminal.

gotab edits the current user's native crontab. It requires the `crontab`
command on your `PATH`. System cron runs the jobs even after you close gotab.

Edits, including pause and resume, stay in memory until you press `s` and
confirm. Reloading or quitting discards unsaved changes. If another tool
changes the installed crontab, gotab refuses to save over it.

### Reviewing pending changes

Press `u` to review the draft. The dashboard marks added (`+`), modified
(`~`), paused (`○`) and resumed (`●`) jobs. Deleted jobs (`−`) appear in
the review with their original schedule and command. Each job counts once,
even if you edit it several times. Reverting an edit or deleting a newly
created job removes it from the review.

Scroll with `↑`/`↓` or `PgUp`/`PgDn`. Press `Esc` to return to the dashboard
or `s` to confirm saving the entire draft.

### External changes

While open, gotab checks the installed crontab every 30 seconds, including
when another tool clears it. A change on the dashboard opens a notice.
`Esc` keeps your draft and leaves a warning on the dashboard. If you're
editing a form, the check leaves the form open. Press `i` on the dashboard
to reload; only confirming the reload discards your draft.

Checks compare the entire installed text, including comments. A read error
is reported separately and never treated as an empty crontab. A confirmed
save checks before backup and again immediately before installation. Native
`crontab` cannot make the final check and installation atomic.

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑/↓` | Navigate jobs |
| `Enter` | Edit selected job |
| `n` | Create new job |
| `d` | Delete selected job |
| `Space` | Toggle pause/resume |
| `r` | Run job now |
| `e` | Inspect the selected job's crontab environment |
| `i` | Reload from system crontab |
| `u` | Review pending changes |
| `s` | Save to system crontab |
| `b` | Back up the installed crontab |
| `l` | View manual run logs |
| `?` | Show keyboard shortcuts |
| `q` / `Ctrl+C` | Quit |

### Job environment

Press `e` to see the declarations above the selected job. For each variable,
the last assignment before that job wins. For example:

```cron
PATH=/opt/homebrew/bin:/usr/bin:/bin
MAILTO=ops@example.org
0 2 * * * backup
MAILTO=""
0 3 * * * cleanup
```

Both jobs share the same search path, but only `cleanup` has mail disabled.
**Declared** values come from the crontab. **Default\*** values are common
cron defaults that may vary by system. **Detected** identifies local information
such as gotab's home directory or a verified Homebrew installation. Neither
defaults nor local observations are measurements of a running cron job.

gotab checks `HOMEBREW_PREFIX`, the `brew` launcher on your terminal's PATH,
and standard macOS and Linux prefixes. It checks for the launcher and library
without running `brew`. For a bare command such as `ffmpeg`, gotab suggests
an absolute path if the tool exists under Homebrew but isn't found in the
declared search path (or `/usr/bin:/bin` when undeclared). This check covers
the first command only, not shell expansions or commands inside scripts.

Use `↑`/`↓` or Page Up/Down to scroll, `v` to reveal or hide custom values,
and `Esc` to return. Custom values are hidden each time you open the panel.
The panel is read-only. Manual runs (`r`) use `sh` and the environment
inherited by gotab, so their executable search path may differ from cron's.

### Scheduling time zones

The dashboard shows the scheduling zone and the abbreviation at the next
run. gotab reads `/etc/localtime` when available. A `TZ` assignment affects
the command environment, not the preview clock.

macOS previews use system time. On Linux, gotab assumes Cronie-style
`CRON_TZ` support when `/usr/sbin/crond` is executable and `/usr/sbin/cron`
is not. This is a heuristic, not detection of the running daemon. Set
`GOTAB_CRON_TZ=1` for a supporting daemon or `GOTAB_CRON_TZ=0` to force
system-time previews. This setting only changes gotab's previews.

With support enabled, `CRON_TZ=America/New_York` applies to subsequent
jobs until replaced or cleared. Unknown zones suppress the next-run preview.
Previews match wall-clock times: a skipped spring hour has no match and a
repeated fall hour can match twice. Cron daemons may apply different rules
for missed or repeated runs.

### Schedule builder

Press `n` to create a job or `Enter` to edit one. Use `Tab` and `Shift+Tab`
to move between fields. On **Schedule**, use the arrow keys to choose Daily,
Hourly, Weekly, Monthly, or Custom. Adjust the day, hour, and minute with the
arrows or type numbers. Choose Custom to enter a cron expression directly.
The expression and preview update as you edit.

`Enter` stages the job and `Esc` cancels the edit. Press `s` in the dashboard
to install staged changes.

## Configuration

Default data directory: `~/.gotab/`

| File | Description |
|------|-------------|
| `backups/` | Plain-text snapshots of the installed crontab (`*.crontab`) |
| `logs/` | Job execution logs |

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GOTAB_HOME` | Data directory for backups and logs | `~/.gotab/` |
| `GOTAB_CRON_TZ` | Honor `CRON_TZ` in previews (`1` or `0`) | Platform-dependent |

Set `GOTAB_HOME` to change where gotab writes backups and manual run logs.
This setting does not change which crontab gotab edits.

## Features

### Job Management
- Add new cron jobs with name, command, and schedule
- Edit existing jobs
- Delete jobs with confirmation
- Pause/resume jobs without deleting
- Run jobs on demand

### Cron Support
- Standard cron syntax (minute, hour, day, month, weekday)
- Lists, stepped ranges, three-letter month and weekday names, and Sunday as `0` or `7`
- Special schedules: `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`, `@hourly`, `@reboot`
- Next-run preview for time-based schedules
- Schedule validation

gotab edits per-user crontabs. The local `crontab` command decides which
extensions it accepts. Lines gotab cannot parse stay in place but aren't shown
as editable jobs. Previews use local time.

### Job names and pauses

For existing entries, gotab displays the executable filename or the script
filename for common interpreters. Changing only the schedule of a native job
doesn't add a comment. Creating, renaming, changing the command, or pausing a
job stores its ID and name in an ordinary comment immediately above the job:

```cron
# gotab: 550e8400-e29b-41d4-a716-446655440000 Database backup
0 2 * * * /opt/backup.sh
```

Pausing prefixes the job line with `# gotab-paused: `, so cron skips it.
gotab only offers to resume such a line if it immediately follows a valid
`# gotab: <UUID> <name>` header. Other commented-out jobs stay untouched.
When editing with `crontab -e`, move the header together with its job.

### Safety Features
- Preserve comments, environment variables, and unrecognized lines in place
- Automatic backup before saving
- Keep pending edits if installation fails

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

MIT License - see [LICENSE](LICENSE) for details.
