# gotab v0.2.1

If v0.2.0 stopped at startup because your default directories had `0755`
permissions, upgrade and start gotab again. With `GOTAB_HOME` unset or
empty, gotab now removes group and other access from `~/.gotab`,
`~/.gotab/backups` and `~/.gotab/logs`, bringing them to `0700`.
This repair requires that you own each directory and already have full
access. It leaves your files and crontab alone.

If you specify a path in `GOTAB_HOME`, existing permissions stay under your control.
Startup errors now identify the affected path and explain what to check.
See [troubleshooting](https://github.com/Psylar87/gotab/blob/v0.2.1/README.md#troubleshooting).

Once the Homebrew tap lists v0.2.1, upgrade with:

```sh
brew update
brew upgrade gotab
gotab --version
```

For a binary install, download the archive for your platform and
`checksums.txt` from this release, then
[verify the archive](https://github.com/Psylar87/gotab/blob/v0.2.1/README.md#download-a-binary).
