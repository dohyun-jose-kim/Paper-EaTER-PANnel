#!/usr/bin/env python3
"""Render SURVEY-INSTRUCTIONS.md and ENTRY-TEMPLATE.md into each category workspace.

Usage: python3 setup_workspaces.py [--force]

Without --force, an existing workspace file is not overwritten.
"""
import csv
import os
import stat
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
REF = HERE.parent
FORCE = "--force" in sys.argv[1:]


def render(template: str, row: dict) -> str:
    out = template
    for key in ("ID", "NAME", "SCOPE"):
        out = out.replace("{{" + key + "}}", row[key])
    return out


def write_readonly(path: Path, text: str) -> str:
    if path.exists():
        if not FORCE:
            return "kept"
        os.chmod(path, stat.S_IRUSR | stat.S_IWUSR)
    path.write_text(text, encoding="utf-8")
    os.chmod(path, stat.S_IRUSR | stat.S_IRGRP | stat.S_IROTH)
    return "written"


def main() -> None:
    instructions = (HERE / "instructions.template.md").read_text(encoding="utf-8")
    entry = (HERE / "entry.template.md").read_text(encoding="utf-8")
    with open(HERE / "categories.tsv", encoding="utf-8", newline="") as fh:
        rows = list(csv.DictReader(fh, delimiter="\t"))
    for row in rows:
        ws = REF / row["DIR"]
        (ws / "entries").mkdir(parents=True, exist_ok=True)
        a = write_readonly(ws / "SURVEY-INSTRUCTIONS.md", render(instructions, row))
        b = write_readonly(ws / "ENTRY-TEMPLATE.md", render(entry, row))
        print(f"{row['ID']}  {row['DIR']}: instructions {a}, template {b}")


if __name__ == "__main__":
    main()
