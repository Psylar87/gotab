"""Generate release notices from the packages compiled into gotab."""

import argparse
import os
from pathlib import Path
import subprocess


def modules():
    found = {}
    template = "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}"
    for system in ("darwin", "linux"):
        for arch in ("amd64", "arm64"):
            lines = subprocess.check_output(
                ["go", "list", "-deps", "-f", template, "./cmd/gotab"],
                env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"),
                text=True,
            )
            for line in lines.splitlines():
                if line:
                    name, version, directory = line.split("\t")
                    if not version or not directory:
                        raise ValueError(f"Missing module version or directory: {name}")
                    found[name, version] = Path(directory)
    return found


def section(title, path):
    text = "\n".join(line.rstrip() for line in path.read_text(encoding="utf-8").splitlines())
    if not text.strip():
        raise ValueError(f"Empty notice: {path}")
    return f"## {title}\n\n```text\n{text.rstrip()}\n```"


def generate():
    root = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    license_file = root / "LICENSE"
    if not license_file.exists():  # Homebrew places LICENSE above libexec.
        license_file = root.parent / "LICENSE"
    sections = [
        "# Third-party notices\n\n"
        "These notices cover the macOS and Linux release builds of gotab.\n"
        "Regenerate with `python3 scripts/notices.py`.",
        section("Go runtime, standard library and bundled Go packages", license_file),
        section("[Unicode data](https://www.unicode.org/license.txt)", Path("scripts/Unicode.txt")),
    ]
    for (name, version), directory in sorted(modules().items()):
        notices = sorted(p for p in directory.iterdir() if p.is_file() and
                         p.name.upper().startswith(("LICENSE", "NOTICE", "COPYING", "COPYRIGHT")))
        if not notices:
            raise ValueError(f"Review licensing for {name}: no notice found")
        for path in notices:
            suffix = f" ({path.name})" if len(notices) > 1 else ""
            sections.append(section(f"{name} {version}{suffix}", path))
    return "\n\n".join(sections) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    output = Path("THIRD_PARTY_NOTICES.md")
    content = generate()
    if args.check:
        if not output.exists() or output.read_text(encoding="utf-8") != content:
            raise SystemExit("Run python3 scripts/notices.py and review the changes")
    else:
        output.write_text(content, encoding="utf-8")
