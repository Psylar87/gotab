# gotab v0.2.2

Press `l` on a job to see the result of its latest manual run. The viewer
shows when it started, how long it took and, on failure, the exit code or
error. Empty streams are hidden. Warnings on stderr can accompany a
successful run.

Long lines wrap. Use `↑`/`↓` or `k`/`j` to scroll, `PgUp`/`PgDn` to page,
`Home`/`End` to jump and `Esc` to return. The viewer reads up to the last
64 KiB of each stream.

New runs keep execution details in a separate private `*.run.log` file.
Older v0.2.1 logs remain readable. No migration is needed. Scheduled jobs
continue to run through native cron.

Once the Homebrew tap lists v0.2.2, run `brew update` and `brew upgrade gotab`.
For a binary install, download the archive for your platform and `checksums.txt`
from this release, then [verify the archive](https://github.com/Psylar87/gotab/blob/v0.2.2/README.md#download-a-binary).
