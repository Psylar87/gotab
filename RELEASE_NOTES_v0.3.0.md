# gotab v0.3.0 — Personalization & PATH Management

If a command works in your terminal but fails under cron, select the job
and press `e` to see where cron looks for commands.

## Manage PATH

- Press `p` to add directories by hand or import selected directories from
  your terminal. Review directory warnings and see which jobs would change
  before saving.
- To change just one job, open its editor and customize PATH. Start with
  the inherited directories or an empty list. Press `R` in Job PATH Manager
  to restore inheritance.

A custom job PATH applies to scheduled and manual runs. Global cron PATH
changes affect scheduled runs only. Native cron continues to run your jobs
even if you uninstall gotab.

## Personalize gotab

- Press `t` to preview nine themes. Press `Enter` to save one or `Esc` to cancel.
- Set the usual frequency and time for new jobs in `~/.gotab/config.toml`.
  You can also choose a time zone for next-run previews without changing
  when cron runs your jobs.
- Choose **Reboot** to run a job when cron starts. The redesigned editor
  shows a live schedule preview and adapts to narrow terminals.

What's New opens once after an upgrade. Press `w` to revisit it, even if
you turn off automatic notices.

## Upgrade

Upgrading leaves your crontab, backups and manual logs in place. Review
pending edits with `u` and press `s` to save with confirmation.

Once the Homebrew tap lists v0.3.0, run `brew update`, then `brew upgrade gotab`.
For a binary install, download your archive and `checksums.txt` from this
release and [verify the archive](https://psylar87.github.io/docs/installation/#prebuilt-binaries).
Building from source requires Go 1.26 or newer.
