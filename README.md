<p align="center">
  <img src="assets/gotablogo.png" width="320" alt="gotab — terminal UI cron manager">
</p>

<p align="center">
  <strong>Edit your crontab, preview the next run, and review changes before you save.</strong>
</p>

<p align="center">
  <a href="https://github.com/Psylar87/gotab/actions/workflows/ci.yml"><img src="https://github.com/Psylar87/gotab/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status on main"></a>
  <a href="#installation"><img src="https://img.shields.io/badge/Homebrew-Install-fab387?logo=homebrew&amp;logoColor=white" alt="Install with Homebrew"></a>
  <a href="https://psylar87.github.io/docs/"><img src="https://img.shields.io/badge/Documentation-Read-cba6f7" alt="Read the gotab documentation"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26%2B-89dceb" alt="Go 1.26 or newer"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-b4befe" alt="macOS and Linux">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-a6e3a1" alt="MIT license"></a>
</p>

<p align="center">
  <a href="https://psylar87.github.io/docs/">Documentation</a> ·
  <a href="#installation">Install</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#keyboard-shortcuts">Shortcuts</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#troubleshooting">Troubleshooting</a>
</p>

gotab opens the same per-user crontab you edit with `crontab -e`. Pick a job
to see its command, schedule in plain English, and next run. System cron
keeps running your jobs even if you close or uninstall gotab.

<p align="center">
  <img src="assets/gotab.gif" width="800" alt="Changing a nightly backup from 2 AM to 3 AM, reviewing the old and new schedules, and confirming the save">
  <br>
  Still images: <a href="assets/dashboard.png">Dashboard</a> · <a href="assets/schedule.png">Schedule builder</a>
</p>

## Installation

You'll need macOS or Linux with `crontab` on your `PATH`. System cron
must be running for scheduled jobs to execute.

### Homebrew (recommended)

Install gotab from the [Psylar87 tap](https://github.com/Psylar87/homebrew-tap)
with [Homebrew](https://brew.sh/):

```sh
brew install psylar87/tap/gotab
```

Homebrew installs Go as needed to build gotab. If prompted to trust the
formula, review [gotab.rb](https://github.com/Psylar87/homebrew-tap/blob/main/Formula/gotab.rb)
before accepting.

Launch the editor:

```sh
gotab
```

<details>
<summary>Update gotab</summary>

```sh
brew update
brew upgrade gotab
```

</details>

<details>
<summary>Uninstall gotab</summary>

```sh
brew uninstall gotab
```

Your scheduled jobs keep running. Your crontab, backups and logs stay in place.

</details>

### Alternative installation methods

<details>
<summary>Download a precompiled binary</summary>

<a name="download-a-binary"></a>

From [GitHub Releases](https://github.com/Psylar87/gotab/releases/latest),
download `checksums.txt` and the `.tar.gz` archive for your machine into
an empty directory. Run `uname -sm` if you're unsure which one to choose.

| Platform | `uname -sm` | Archive suffix |
|---|---|---|
| macOS, Apple silicon | `Darwin arm64` | `darwin_arm64.tar.gz` |
| macOS, Intel | `Darwin x86_64` | `darwin_amd64.tar.gz` |
| Linux, ARM64 | `Linux aarch64` or `Linux arm64` | `linux_arm64.tar.gz` |
| Linux, x86-64 | `Linux x86_64` | `linux_amd64.tar.gz` |

In that directory, set `archive` to the filename you downloaded. This
example uses macOS on Apple silicon:

```sh
archive=gotab_0.2.2_darwin_arm64.tar.gz
awk -v file="$archive" '$2 == file' checksums.txt | shasum -a 256 -c -
```

On Linux, you can replace `shasum -a 256 -c -` with `sha256sum -c -`.
**Continue only if the command prints your filename followed by `OK`.**
Then extract the binary, check its version and install it for your user:

```sh
tar -xzf "$archive" gotab
./gotab --version
mkdir -p "$HOME/.local/bin"
install -m 755 gotab "$HOME/.local/bin/gotab"
```

Make sure `$HOME/.local/bin` is on your `PATH`. To uninstall, remove
`$HOME/.local/bin/gotab`. Your crontab, backups and logs stay in place.

</details>

<details>
<summary>Install with Go</summary>

Use Go 1.26 or newer. The v0.2.2 release also builds with Go 1.25.
Make sure your Go binary directory is on your `PATH` (usually `~/go/bin`),
then run:

```bash
go install github.com/Psylar87/gotab/cmd/gotab@latest
```

</details>

<details>
<summary>Build from source</summary>

With Git and Go 1.26 or newer installed, run:

```bash
git clone https://github.com/Psylar87/gotab.git
cd gotab
go build -o gotab ./cmd/gotab
./gotab
```

</details>

## Quick start

Open `gotab` to move a nightly backup from 2 AM to 3 AM, as shown above:

1. Select the job with `↑` or `↓` and press `Enter`. Use `n` instead to create one.
2. Press `Tab` to reach the hour. Change it to `03` and check the live preview.
3. Press `Enter` to stage the edit, then `u` to compare the old and new schedules.
4. Press `s` and confirm with `Enter` to install the draft. To leave without
   saving, return to the dashboard with `Esc`, press `q`, and confirm.

**Edits stay in memory until you confirm a save.** This includes pauses,
resumes and deletions. Running a job manually with `r` is immediate.

If a panel doesn't fit, enlarge the terminal before continuing. `Esc` still
backs out of a hidden prompt. Control characters in job details and logs
appear as `�` on screen. The underlying crontab and log files stay intact.

Run `gotab --help` for a quick guide or `gotab --version` to check the build.

## Keyboard shortcuts

The dashboard shows common shortcuts on one line, with `l` (Logs) beside
`r` (Run) when space allows. Press `?` (**More**) for
the full dashboard reference. Scroll with `↑`/`↓` or `k`/`j` when space is
limited. Press `Esc` or `?` to return, then use any shortcut directly on
the dashboard, even if it isn't shown in the footer.

| Dashboard key | Action |
|---|---|
| `↑` / `↓` or `k` / `j` | Select a job |
| `n` / `Enter` | Create a job / edit the selected job |
| `Space` | Pause or resume |
| `d` | Stage a deletion after confirmation |
| `u` | Review pending changes |
| `s` | Save all changes after confirmation |
| `i` | Reload the installed crontab after confirmation |
| `b` | Back up the installed crontab |
| `e` | Inspect the selected job's environment |
| `p` | Manage cron's PATH |
| `r` / `l` | Run now / view manual run logs |
| `t` | Preview and save a theme |
| `?` | Show keyboard shortcuts |
| `q` / `Ctrl+C` | Quit after confirmation |

In **Themes**, use `↑`/`↓` or `k`/`j` to preview colors. `▸` marks the
preview and `✓` marks the applied theme. Press `Enter` to apply and save or `Esc`
to cancel. Navigation wraps: press `↑` from Catppuccin Mocha (the default)
to preview Terminal Native. Saving a theme never installs a crontab.

In **Job Logs**, `↑`/`↓` or `k`/`j` scroll one line, `PgUp`/`PgDn` move
one page, and `Home`/`End` jump to the first or last available line.
Long lines wrap. The viewer opens at the end of the latest manual run.
Press `Esc` to return to the dashboard.

## Schedules

In **New Job** or **Edit Job**, `▸` marks the active field. Move with `Tab`
and `Shift+Tab`. Use `←`/`→` to select **Daily**, **Hourly**, **Weekly**,
**Monthly**, **Reboot**, or **Custom**. Adjust the day or time with `↑`/`↓` or type
numbers. Long commands scroll horizontally as you move the cursor.

**Preview** updates the expression, schedule description, next run and
scheduling time zone as you edit. A new job inherits the declarations at
the end of the crontab. Paused jobs stay paused. `Enter` stages the edit
for review; `Esc` cancels it. Installing changes still requires `s` and
confirmation on the dashboard.

Choose **Reboot** to run at startup (`@reboot`). Some systems also run
these jobs when the cron service restarts. The network and other services
may still be starting when the job runs.

For a new job, **Custom** starts empty. Type directly or press `Tab` to
edit the expression. Switching frequencies keeps your custom draft.
When editing a job, Custom starts with its existing schedule.
Enter a shortcut like `@reboot` or a five-field expression such as `0 9 * * MON-FRI`
(weekdays at 9 AM). gotab supports lists, stepped ranges, three-letter
month and weekday names, Sunday as `0` or `7`, and these shortcuts:
`@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`,
`@hourly` and `@reboot`. Your local `crontab` decides which extensions it accepts.

## How saving works

gotab preserves comments, environment declarations, manually disabled jobs,
and lines it can't parse. It backs up the installed text before installing
changes. If backup or installation fails, your draft stays open in memory.

<details>
<summary>Review pending changes</summary>

Press `u` to review the draft. The dashboard marks added (`+`), modified
(`~`), paused (`○`) and resumed (`●`) jobs. Deleted jobs (`−`) appear in
the review with their original schedule and command. Each job counts once,
even if you edit it several times. Reverting an edit or deleting a newly
created job removes it from the review. The summary counts job and PATH
changes separately. Each PATH edit shows the previous and proposed values
and any safety warnings from the draft. Paused and resumed jobs show their
status transition alongside the schedule and command.

Scroll with `↑`/`↓` or `PgUp`/`PgDn`. Press `Esc` to return to the dashboard
or `s` to confirm saving the entire draft.

</details>

<details>
<summary>Edits made outside gotab</summary>

By default, gotab checks the installed crontab every 30 seconds, including
when another tool clears it. A change on the dashboard opens a notice.
`Esc` keeps your draft and leaves a warning on the dashboard. If you're
editing a form, the check leaves the form open. Press `i` on the dashboard
to reload; only confirming the reload discards your draft.

Checks compare the entire installed text, including comments. A read error
is reported separately and never treated as an empty crontab. A confirmed
save checks before backup and again immediately before installation. Native
`crontab` cannot make the final check and installation atomic.

</details>

<details>
<summary>Job names and paused jobs in crontab -e</summary>

For existing entries, gotab displays the executable filename or the script
filename for common interpreters. Changing only the schedule of a native job
doesn't add a comment, even if you tried a custom PATH and restored inheritance
before saving. Creating, renaming, changing the command, or pausing a
job stores its ID and name in an ordinary comment immediately above the job:

```cron
# gotab: 550e8400-e29b-41d4-a716-446655440000 Nightly backup
0 3 * * * /opt/scripts/backup.sh
```

Pausing prefixes the job line with `# gotab-paused: `, so cron skips it.
gotab only offers to resume such a line if it immediately follows a valid
`# gotab: <UUID> <name>` header. Other commented-out jobs stay untouched.
When editing with `crontab -e`, move the header together with its job.

</details>

## Configuration

| Variable | Purpose | Default |
|---|---|---|
| `GOTAB_HOME` | Directory for preferences, backups and manual run logs | `~/.gotab/` |
| `GOTAB_THEME` | Temporary theme ID, e.g. `GOTAB_THEME=nord gotab` | Saved theme or Catppuccin Mocha |
| `NO_COLOR` | Any nonempty value disables color, including overrides | Unset |
| `GOTAB_CRON_TZ` | Honor `CRON_TZ` in previews (`1` or `0`) | Platform-dependent |

`backups/` holds plain-text `*.crontab` snapshots and `logs/` holds output
from manual runs. Changing `GOTAB_HOME` doesn't change which crontab you edit.
Use a trusted location. The data directory and both subdirectories must be
owned by you, private (`0700`) and free of symlinks at those three paths.
If your home directory is unavailable, set `GOTAB_HOME` explicitly.

With `GOTAB_HOME` unset or empty, gotab removes group and other access
from `~/.gotab`, `~/.gotab/backups` and `~/.gotab/logs` at startup if
you own them and already have full access. This fixes older `0755`
directories without changing the files inside. With an explicit
`GOTAB_HOME`, gotab leaves existing directory permissions alone.

On first launch, gotab creates `config.toml` in the data directory
with these defaults:

```toml
[appearance]
theme = "catppuccin-mocha"
show_whats_new = true

[scheduling]
default_frequency = "daily"
default_time = "02:00"
timezone = "system"

[editor]
external_check_interval = 30
```

After an upgrade, **What's New** shows the installed release’s highlights
once. Press `Esc` to close, or `Space` then `Enter` to disable future popups.
Press `w` on the dashboard to reopen them anytime. Set `show_whats_new = true`
to re-enable automatic highlights. Version tracking is local to `state.toml`
in the data directory and needs no network connection.

Restart gotab after editing. New jobs accept `daily`, `hourly` (minute
only), `weekly` (Monday), `monthly` (first day), `reboot` or `custom`
(empty expression). Use `HH:MM` in 24-hour time. These defaults leave
existing jobs unchanged. The polling interval is in seconds (1–86400).
Saving always checks the installed crontab again.

`timezone = "system"` follows the OS. Use an IANA name like `UTC` to
display upcoming runs in another zone. The schedule still uses cron's
clock. Supported `CRON_TZ` declarations take precedence in the preview.

Applying a theme updates only its value, preserving comments and other
settings. A valid `GOTAB_THEME` overrides the saved theme and
keeps changes temporary until you exit. Unknown overrides are ignored with
a warning. `NO_COLOR` affects rendering only.

Theme IDs: `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`,
`catppuccin-latte`, `tokyo-night`, `dracula`, `nord`, `gruvbox-dark` and
`terminal-native`.

gotab writes `config.toml` atomically with mode `0600`.
It removes excess permissions from your own regular file,
respects read-only files and rejects links, other owners and files larger
than 64 KiB. If the file is invalid or inaccessible, gotab warns you and
leaves its contents intact. You can still change themes for the session.

Each manual run replaces that job's previous stdout and stderr logs.
gotab stores the start time, duration and result separately in a private
`*.run.log` file. The viewer also reads the summaries in older stderr logs.
Times use your local time zone. A command can write warnings to stderr and
still succeed. **Unknown** means a completed result could not be verified.
gotab rejects overlapping manual runs of the same job in the same log
directory. This doesn't prevent cron from running it on schedule.
The viewer reads the last 64 KiB of each stream. Output on disk can still
grow during a run. Keep logs private (`0600`); linked files are rejected.

<details>
<summary>Manage cron's PATH</summary>

Press `p` on the dashboard. Cron searches directories in order when a job
uses a command like `rclone` without an absolute path. A `PATH` declaration
applies to subsequent jobs until the next `PATH`. If there are multiple
scopes, select the one you want to edit. Paused jobs inherit it when resumed.

If there is no declaration, gotab suggests `/usr/bin:/bin`. Your cron
daemon's actual default may differ. Opening the manager makes no changes.

- `a` adds directories at the end. Use absolute paths, including spaces, or
  start with `~`, `$HOME` or `${HOME}`. Separate multiple paths with colons.
- `i` lists the PATH inherited by gotab. Use `Space` to select directories,
  `Enter` to review and `Enter` again to import in terminal order. gotab
  never sources shell configuration files.
- `Enter` edits, `d` removes, `K`/`J` move a directory up/down and `v`
  previews the value. Changing priority can change which program runs.
- Where available, `R` reviews removing a declaration to restore cron's
  default. An empty directory list cannot be saved as `PATH=`.

Press `s` in the manager to review affected jobs, then `Enter` to stage.
On the dashboard, `u` reviews all pending changes and `s` asks for
confirmation before backing up and installing the crontab. If directory
checks change before saving, reopen `p` and review again with `s`.

Review missing directories and permission warnings carefully. Anyone
who can write to a search directory may be able to replace programs.
gotab blocks unsafe entries such as world-writable directories and relative
paths. If an existing scope cannot be safely edited, its text is preserved;
inspect it with `crontab -e`. Global changes do not affect your terminal
PATH or manual runs.

**Set PATH for one job**

In New Job or Edit Job, press `Tab` to reach **Job PATH**, then `Enter`.
Jobs inherit the PATH above them by default. Copy it or start empty and
add directories manually or import selected ones. If no PATH is declared,
gotab offers `/usr/bin:/bin` as a starting point. A custom copy stays
independent of later global edits.

Press `s` to review the job's PATH, then `Enter` to apply it to the form.
Use `y` when prompted to confirm removing system directories. To restore
inheritance, open the job's PATH again and press `R`. Save the job form
to stage both changes together, or press `Esc` in the form to discard them.
The dashboard still requires a separate save and confirmation.

The job runs a native `export PATH='…';` before its command. This requires
sh, bash, dash or zsh in `/bin` or `/usr/bin`. Cron treats `%` as input,
so custom directories cannot contain it. The export runs after shell
startup and can change the initial exit status seen by the command.

</details>

<details>
<summary>Job environment and Homebrew paths</summary>

The selected job's **PATH** row shows **Inherited**, **Custom** with a
directory count, or **Unverified**. Press `e` to inspect Job Environment
even when the dashboard is too narrow to show the shortcut.
A custom **Job PATH** appears separately from the inherited **Cron PATH**.
The shell applies the custom PATH for scheduled and manual runs.
Global PATH edits leave that override in place. If the job ID or command
no longer matches its PATH marker, gotab flags the mismatch and shows the
full command. A handwritten `export PATH` alone stays part of the command.

When you resume a job or change an active job's command or schedule, gotab
checks its custom PATH. Press `u` to review directory warnings. If directory
permissions or link targets change during the save, gotab stops before
installation. You can still pause or delete a job with an unsafe PATH.

For each variable, the last assignment before that job wins. For example:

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
Manual runs pass the whole command to `sh -c`. In a scheduled command,
many cron implementations treat the first unescaped `%` as the start of
standard input and later ones as newlines, even inside shell quotes.
Check commands containing `%` before pressing `r`: text intended as input
for cron may be interpreted as shell commands during a manual run.

</details>

<details>
<summary>Scheduling time zones and daylight saving time</summary>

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

</details>

## Troubleshooting

<details>
<summary>Common issues and solutions</summary>

**Colors look different between terminals.** True color gives the closest
match to each palette. In 256-color terminals, gotab approximates the colors.
Choose Terminal Native to use your terminal's colors and background.

**Startup reports a directory permission error.** Check the path in the
message with `ls -ld`. Only use the suggested `chmod 700` command for a
directory you own and use exclusively for gotab. Avoid recursive changes.
For a shared location, symlink or directory owned by someone else, choose
a new private location instead, for example `GOTAB_HOME="$HOME/.gotab-data" gotab`.
Existing backups and logs stay in their original location.

**A job works with `r` but fails on schedule.** Press `e` to compare the
job's `PATH` with your terminal's. Try an absolute path to the executable.
`l` shows manual runs only. Check your system's cron logs for scheduled runs.

**A line is missing from the dashboard.** Check `crontab -l` for the current
user. Unsupported entries and manually commented jobs remain in the crontab
but aren't listed as editable jobs.

**Saving is blocked by an external change.** Press `Esc` to keep your draft.
Review it with `u` and copy out any edits you want to keep before confirming
a reload with `i`. Reapply those edits to the updated crontab.

</details>

## Documentation

<details>
<summary>Official website and guides</summary>

Visit the [official gotab website](https://psylar87.github.io/) to search the
documentation, explore scheduling examples, or see what's new in the
[changelog](https://psylar87.github.io/changelog/).

- [Getting started](https://psylar87.github.io/docs/) — Try a schedule change without saving it.
- [Installation](https://psylar87.github.io/docs/installation/) — Install, update, or uninstall gotab.
- [Keyboard shortcuts](https://psylar87.github.io/docs/shortcuts/) — Find the keys for each screen.
- [Schedules](https://psylar87.github.io/docs/schedules/) — Build a schedule or read a cron expression.
- [Troubleshooting](https://psylar87.github.io/docs/troubleshooting/) — Check why a job didn't run.

</details>

## Contributing

See the [contributing guide](CONTRIBUTING.md) for setup and testing, the
[changelog](CHANGELOG.md) for recent changes, and the [security policy](SECURITY.md)
to report a vulnerability privately.

<a name="acknowledgments"></a>

<details>
<summary><strong>Acknowledgments</strong></summary>

gotab adapts colors from Catppuccin, Tokyo Night, Dracula, Nord and Gruvbox.
See the [palette credits and licenses](THIRD_PARTY_NOTICES.md#theme-palettes).

The gotab logo is an AI-generated interpretation of the
[Go Gopher](https://go.dev/doc/gopher/), created by Renée French.
The original artwork is licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
gotab is an independent project with no affiliation with or endorsement
from Google or the Go project.

</details>

## License

The gotab source code is available under the [MIT License](LICENSE).
See [third-party notices](THIRD_PARTY_NOTICES.md) for the licenses and
copyright notices included with the release binaries.
