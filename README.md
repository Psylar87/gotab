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
  <a href="#installation">Install</a> ·
  <a href="#features">Features</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#keyboard-shortcuts">Shortcuts</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#documentation">Documentation</a>
</p>

gotab is a terminal editor for the same user crontab you open with `crontab -e`.
Select a job to see its command, schedule in plain English, and next run.
System cron keeps running your jobs even if you close or uninstall gotab.

<p align="center">
  <img src="assets/gotab.gif" width="800" alt="Moving Nightly backup from 2 AM to 3 AM, adding /usr/local/bin to its PATH, reviewing both changes and confirming the save">
  <br>
  <a href="assets/dashboard.png">Dashboard</a> ·
  <a href="assets/schedule.png">Job editor</a> ·
  <a href="assets/themes.png">Themes</a> ·
  <a href="assets/path-manager.png">PATH Manager</a> ·
  <a href="assets/pending-changes.png">Pending changes</a>
</p>

## Installation

Requires macOS or Linux, `crontab` on your `PATH` and a running cron service.

### Homebrew (recommended)

Install from the [Psylar87 tap](https://github.com/Psylar87/homebrew-tap)
with [Homebrew](https://brew.sh/):

```sh
brew install psylar87/tap/gotab
```

Homebrew installs Go as needed. If prompted, review
[gotab.rb](https://github.com/Psylar87/homebrew-tap/blob/main/Formula/gotab.rb)
before accepting. Launch gotab as the crontab owner:

```sh
gotab
```

<details>
<summary>Update gotab</summary>

```sh
brew update
brew upgrade gotab
gotab --version
```

</details>

<details>
<summary>Uninstall gotab</summary>

```sh
brew uninstall gotab
```

Your crontab, backups and manual logs stay in place. Paused jobs stay paused.

</details>

<details>
<summary>Alternative installation methods</summary>

<a name="download-a-binary"></a>

**Prebuilt binary:** Download the archive for your system and `checksums.txt`
from the same [GitHub release](https://github.com/Psylar87/gotab/releases/latest).
Follow the [verification and installation steps](https://psylar87.github.io/docs/installation/#prebuilt-binaries).
Continue only if the checksum check prints your exact filename followed by `OK`.

**Go:** With Go 1.26 or newer and your Go binary directory on `PATH`, run:

```sh
go install github.com/Psylar87/gotab/cmd/gotab@latest
```

**From source** (Git and Go 1.26+):

```sh
git clone https://github.com/Psylar87/gotab.git
cd gotab
go build -o gotab ./cmd/gotab
./gotab
```

</details>

## Features

- **Schedule preview** — Check the next run and time zone for a preset or custom cron expression.
- **Job management** — Create, edit, pause, resume or remove jobs.
- **PATH management** — Type directories or import selected ones from your terminal for one job or several.
- **Personalization** — Preview nine themes and set a default schedule for new jobs in `config.toml`.
- **Change review** — Compare the original and proposed schedules, commands and PATH values before saving.
- **Manual runs** — Inspect the latest output, duration and exit status for each job.

If a command works in your terminal but fails on schedule, press `e` to
inspect the job's environment. A custom job PATH applies to both scheduled
and manual runs. Global cron PATH changes apply only to scheduled jobs.

## Quick start

To try just the schedule change from the demo, move a nightly backup from 2 AM to 3 AM:

1. Select the job with `↑` or `↓`, check its command and press `Enter`.
2. Press `Tab` until you reach the hour. Change it to `03` and check the preview.
3. Press `Enter` to stage the edit, then `u` to compare the old and new schedules.
4. Press `s` and confirm with `Enter` to install **all** pending changes.
   To discard the entire draft instead, return to the dashboard with `Esc`,
   press `q` and confirm.

> **`r` runs the selected command immediately, including unsaved edits.**
> Quitting without saving cannot undo a manual run. Read the
> [manual run safety guide](https://psylar87.github.io/docs/logs/#before-pressing-r)
> first, especially for commands containing `%`.

## Keyboard shortcuts

| Dashboard key | Action |
| --- | --- |
| `↑` / `↓` or `k` / `j` | Select a job |
| `n` / `Enter` | Create or edit a job |
| `Space` | Pause or resume |
| `u` | Review pending changes |
| `s` | Save with confirmation |
| `p` | Open PATH Manager |
| `t` | Preview themes or check the active 16-color fallback |
| `w` | Reopen What's New |
| `r` / `l` | Run now or view manual logs |
| `?` | Show all dashboard shortcuts |
| `q` | Quit with confirmation |

## How it works

gotab keeps edits in memory until you confirm a save. It preserves unrelated
comments, environment declarations, manually disabled jobs and lines it
can't parse. You can continue using `crontab -e` between sessions.

Before installing changes, gotab checks for outside edits, backs up the
installed crontab and checks again. If the crontab changed or the backup
failed, your draft stays open. Native cron handles scheduling without a
gotab background service or database.

<a name="configuration"></a>

Keep `~/.gotab/`, `~/.gotab/backups/` and `~/.gotab/logs/` private.
Backups and logs can contain sensitive commands and output. Setting
`GOTAB_HOME` changes where gotab stores data. It still opens your real
user crontab.

## Documentation

[Search the gotab guides](https://psylar87.github.io/docs/) or jump to:

- [Installation](https://psylar87.github.io/docs/installation/) · [Keyboard shortcuts](https://psylar87.github.io/docs/shortcuts/) · [Schedule examples](https://psylar87.github.io/docs/schedules/)
- [Saving and backups](https://psylar87.github.io/docs/saving/) · [Job environment](https://psylar87.github.io/docs/environment/) · [Configuration and permissions](https://psylar87.github.io/docs/configuration/)
- [Manual runs and logs](https://psylar87.github.io/docs/logs/) · [Time zones](https://psylar87.github.io/docs/time-zones/) · [Troubleshooting](https://psylar87.github.io/docs/troubleshooting/)

## Contributing

See the [contributing guide](CONTRIBUTING.md) for setup and testing, the
[changelog](CHANGELOG.md) for recent changes, and the [security policy](SECURITY.md)
to report a vulnerability privately.

<a name="acknowledgments"></a>

<details>
<summary><strong>Acknowledgments</strong></summary>

gotab adapts colors from Catppuccin, Tokyo Night, Dracula, Nord and Gruvbox.
Some colors are adjusted for contrast in 256-color terminals.
With only 16 colors, gotab automatically uses Terminal Native. Press `t` to
see your preferred theme. It applies again in a 256-color or TrueColor terminal.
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
