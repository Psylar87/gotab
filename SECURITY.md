# Security Policy

## Supported Versions

The following versions of gotab are currently supported with security updates:

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

Use GitHub's [private vulnerability reporting form](https://github.com/Psylar87/gotab/security/advisories/new)
to send a report to the maintainers. If the form is unavailable, ask
[@Psylar87](https://github.com/Psylar87) in an issue to enable private
reporting. Keep vulnerability details, crontab entries and logs out of
public issues and comments.

Please include the following information:
- Type of vulnerability
- Full paths of source file(s) related to the vulnerability
- Location of the affected source code
- Any special configuration required to reproduce the issue
- Step-by-step instructions to reproduce the issue
- Proof-of-concept or exploit code (if possible)
- Impact of the issue

## Security Best Practices

When using gotab, keep in mind:

1. **Cron job commands**: Only run trusted commands. gotab executes whatever cron jobs you configure.
2. **System crontab**: Saving to the system crontab requires appropriate permissions.
3. **Database**: The database file contains your job configurations. Protect it accordingly.
4. **Logs**: Job output logs may contain sensitive information. Handle with care.

## Response Timeline

- **Acknowledgment**: Within 24 hours
- **Initial Assessment**: Within 3 days
- **Fix Timeline**: Depends on severity (critical issues prioritized)
