# gotab v0.2.1

Older builds could leave `~/.gotab`, `backups/` and `logs/` at `0755`,
causing v0.2.0 to stop at startup. With the default storage location,
gotab now tightens those directories to `0700` when you own them and
already have full access. The repair leaves your files and crontab alone.

If you set `GOTAB_HOME`, existing permissions stay under your control.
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
