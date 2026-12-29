# gotab v0.2.0

The first public release of gotab opens the same per-user crontab you edit
with `crontab -e`. Preview the next run, change a schedule and compare the
result with the installed job before saving. System cron keeps running your
jobs after you close or uninstall gotab.

## Install

Download the archive for macOS (`darwin`) or Linux and your processor
(`amd64` or `arm64`) from the assets below. Download `checksums.txt` from
the same release and [verify the archive before installing](https://github.com/Psylar87/gotab/blob/v0.2.0/README.md#download-a-binary).
The binaries require `crontab` on your `PATH`.

With Go 1.25 or newer, you can also install this version from source:

```sh
go install github.com/Psylar87/gotab/cmd/gotab@v0.2.0
```

Run `gotab --version` to check the installation, then `gotab` to open
the dashboard. Press `?` for keyboard shortcuts.

## Editing and saving

- Press `n` to create a job or `Enter` to edit one. Pick a preset or type
  a custom cron expression. `Space` stages a pause or resume.
- Press `u` to review the draft. Reverting an edit clears its marker and
  restores the original text.
- Press `s` and confirm to install your changes. gotab backs up the installed
  crontab first. If it detects an external edit, it keeps your draft and
  stops the save. Confirming a reload with `i` discards the draft.

## Working with native cron

Comments, environment declarations, manually disabled jobs and unsupported
lines stay in place. Job names and pauses use comments that you can also
edit with `crontab -e`.

Press `e` to inspect a job's environment and preview time zone. Custom
environment values are hidden until you press `v`.

**`r` runs the command immediately.** Manual runs use `sh` and gotab's
environment. Cron can treat text after an unescaped `%` as standard input;
manual runs pass the whole command to the shell. Press `l` to see the
latest manual run's output.

## Backups and logs

Backups and logs may contain sensitive data. gotab stores them under
`~/.gotab/` by default. Set `GOTAB_HOME` to choose a different directory.
The data directory and its `backups/` and `logs/` subdirectories must be
private (`0700`) and owned by you.
