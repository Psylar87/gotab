<p align="center">
  <img src="assets/gotablogo.png" alt="gotab logo" />
</p>


## Overview

gotab provides a friendly terminal interface for managing your crontab. It offers a safer alternative to editing the plain text crontab file directly, with features like:
- Visual job management (add, edit, delete, pause, resume)
- Import from existing crontab
- Safe write with automatic backup and rollback
- Job execution logging
- Cron schedule validation with human-readable previews

## Installation

```bash
go install github.com/Psylar87/gotab@latest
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

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑/↓` | Navigate jobs |
| `Enter` | Edit selected job |
| `n` | Create new job |
| `d` | Delete selected job |
| `Space` | Toggle pause/resume |
| `r` | Run job now |
| `i` | Import from system crontab |
| `s` | Save to system crontab |
| `b` | Backup current jobs |
| `l` | View job logs |
| `q` / `Ctrl+C` | Quit |

## Configuration

Default data directory: `~/.gotab/`

| File | Description |
|------|-------------|
| `gotab.db` | SQLite database containing jobs |
| `backups/` | Backup files |
| `logs/` | Job execution logs |

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GOTAB_DB_PATH` | Database directory | `~/.gotab/` |

## Features

### Job Management
- Add new cron jobs with name, command, and schedule
- Edit existing jobs
- Delete jobs with confirmation
- Pause/resume jobs without deleting
- Run jobs on demand

### Cron Support
- Standard cron syntax (minute, hour, day, month, weekday)
- Special schedules: `@yearly`, `@monthly`, `@weekly`, `@daily`, `@hourly`, `@reboot`
- Human-readable schedule preview
- Schedule validation

### Safety Features
- Import from existing system crontab
- Automatic backup before saving
- Rollback on failure

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

MIT License - see [LICENSE](LICENSE) for details.
