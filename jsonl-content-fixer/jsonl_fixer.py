#!/usr/bin/env python3
"""Fix JSONL conversation files where user message content is a plain string instead of an array.

Voice-dictated messages sometimes get stored as:
    {"role": "user", "content": "hello"}
instead of:
    {"role": "user", "content": [{"type": "text", "text": "hello"}]}

This breaks context compaction which expects the array-of-objects format.
"""

import argparse
import json
import shutil
import sys
from pathlib import Path


def fix_message_content(line: str) -> tuple[str, bool]:
    """Fix a single JSONL line if it contains a user message with string content.

    Returns the (possibly modified) line and whether it was changed.
    """
    stripped = line.strip()
    if not stripped:
        return line, False

    try:
        record = json.loads(stripped)
    except json.JSONDecodeError:
        return line, False

    changed = _fix_content_recursive(record)
    if not changed:
        return line, False

    return json.dumps(record, ensure_ascii=False) + "\n", True


def _fix_content_recursive(obj: object) -> bool:
    """Walk the object tree and fix any user message with string content.

    Returns True if any modification was made.
    """
    if not isinstance(obj, dict):
        return False

    changed = False

    # Fix this object if it's a user message with string content
    if obj.get("role") == "user" and isinstance(obj.get("content"), str):
        obj["content"] = [{"type": "text", "text": obj["content"]}]
        changed = True

    # Recurse into nested dicts and lists
    for value in obj.values():
        if isinstance(value, dict):
            changed |= _fix_content_recursive(value)
        elif isinstance(value, list):
            for item in value:
                changed |= _fix_content_recursive(item)

    return changed


def fix_file(path: Path, *, dry_run: bool = False, no_backup: bool = False) -> int:
    """Fix a single JSONL file. Returns the number of lines changed."""
    lines = path.read_text(encoding="utf-8").splitlines(keepends=True)
    fixed_lines: list[str] = []
    num_fixed = 0

    for line in lines:
        new_line, changed = fix_message_content(line)
        fixed_lines.append(new_line)
        if changed:
            num_fixed += 1

    if num_fixed == 0:
        return 0

    if dry_run:
        return num_fixed

    if not no_backup:
        backup_path = path.with_suffix(path.suffix + ".bak")
        shutil.copy2(path, backup_path)

    path.write_text("".join(fixed_lines), encoding="utf-8")
    return num_fixed


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Fix JSONL conversation files with string-type user message content.",
    )
    parser.add_argument(
        "paths",
        nargs="+",
        type=Path,
        help="JSONL files or directories to scan",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Report what would be changed without modifying files",
    )
    parser.add_argument(
        "--no-backup",
        action="store_true",
        help="Skip creating .bak backup files",
    )
    args = parser.parse_args(argv)

    files: list[Path] = []
    for p in args.paths:
        if p.is_dir():
            files.extend(sorted(p.rglob("*.jsonl")))
        elif p.is_file():
            files.append(p)
        else:
            print(f"warning: skipping {p} (not found)", file=sys.stderr)

    if not files:
        print("No JSONL files found.", file=sys.stderr)
        return 1

    total_fixed = 0
    for f in files:
        n = fix_file(f, dry_run=args.dry_run, no_backup=args.no_backup)
        if n > 0:
            action = "would fix" if args.dry_run else "fixed"
            print(f"{action} {n} message(s) in {f}")
            total_fixed += n

    if total_fixed == 0:
        print("All files are already correct.")
    elif args.dry_run:
        print(f"\n{total_fixed} message(s) would be fixed (dry run).")
    else:
        print(f"\n{total_fixed} message(s) fixed.")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
