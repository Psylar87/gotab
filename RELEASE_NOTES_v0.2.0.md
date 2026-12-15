# gotab v0.2.0 — Draft

gotab is a terminal editor for your existing crontab. Open it with `gotab`,
review the jobs already installed for your user, and edit schedules with
presets or a custom cron expression. System cron runs the jobs, even after
you close or uninstall gotab.

## Editing and saving

- Press `n` to create a job or `Enter` to edit one. Check the upcoming run
  times as you adjust the schedule. `Space` pauses or resumes a selected job.
- Press `u` to review the draft. Reverting an edit clears its marker and
  restores the original text.
- Press `s` and confirm to install your changes. gotab backs up the installed
  crontab first. If it detects an external edit, it keeps your draft and
  stops the save. Confirming a reload with `i` discards the draft.

## Working with native cron

Comments, environment declarations, manually disabled jobs and unsupported
lines stay in place. Job names and pauses use comments that you can also
edit with `crontab -e`.

Press `e` to inspect a job's environment and preview time zone. `r` runs the
command immediately using gotab's environment, which can differ from cron's.
Press `l` to review manual run logs.

## Requirements and files

Use macOS or Linux with `crontab` on your `PATH`. Backups and manual run
logs go under `~/.gotab/` by default. Set `GOTAB_HOME` to use a different
directory. Press `?` in the dashboard for keyboard shortcuts.
