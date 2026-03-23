"""Tests for jsonl_fixer."""

import json
from pathlib import Path

from jsonl_fixer import fix_file, fix_message_content, main


class TestFixMessageContent:
    def test_fixes_user_message_with_string_content(self):
        record = {"type": "message", "message": {"role": "user", "content": "hello"}}
        line = json.dumps(record) + "\n"
        result, changed = fix_message_content(line)
        assert changed is True
        parsed = json.loads(result)
        assert parsed["message"]["content"] == [{"type": "text", "text": "hello"}]

    def test_leaves_user_message_with_array_content(self):
        record = {
            "type": "message",
            "message": {
                "role": "user",
                "content": [{"type": "text", "text": "hello"}],
            },
        }
        line = json.dumps(record) + "\n"
        result, changed = fix_message_content(line)
        assert changed is False
        assert result == line

    def test_leaves_assistant_message_with_string_content(self):
        record = {"role": "assistant", "content": "response"}
        line = json.dumps(record) + "\n"
        result, changed = fix_message_content(line)
        assert changed is False

    def test_handles_empty_string_content(self):
        record = {"role": "user", "content": ""}
        line = json.dumps(record) + "\n"
        result, changed = fix_message_content(line)
        assert changed is True
        parsed = json.loads(result)
        assert parsed["content"] == [{"type": "text", "text": ""}]

    def test_handles_empty_line(self):
        result, changed = fix_message_content("\n")
        assert changed is False

    def test_handles_invalid_json(self):
        result, changed = fix_message_content("not json\n")
        assert changed is False
        assert result == "not json\n"

    def test_handles_nested_message(self):
        record = {
            "type": "message",
            "message": {"role": "user", "content": "nested voice msg"},
        }
        line = json.dumps(record) + "\n"
        result, changed = fix_message_content(line)
        assert changed is True
        parsed = json.loads(result)
        assert parsed["message"]["content"] == [
            {"type": "text", "text": "nested voice msg"}
        ]

    def test_preserves_unicode(self):
        record = {"role": "user", "content": "caf\u00e9 \u2603"}
        line = json.dumps(record, ensure_ascii=False) + "\n"
        result, changed = fix_message_content(line)
        assert changed is True
        parsed = json.loads(result)
        assert parsed["content"][0]["text"] == "caf\u00e9 \u2603"


class TestFixFile:
    def test_fixes_file_and_creates_backup(self, tmp_path: Path):
        jsonl = tmp_path / "conv.jsonl"
        records = [
            {"role": "user", "content": "hello"},
            {"role": "assistant", "content": [{"type": "text", "text": "hi"}]},
            {"role": "user", "content": "bye"},
        ]
        jsonl.write_text(
            "\n".join(json.dumps(r) for r in records) + "\n", encoding="utf-8"
        )

        n = fix_file(jsonl)
        assert n == 2

        backup = tmp_path / "conv.jsonl.bak"
        assert backup.exists()

        lines = jsonl.read_text(encoding="utf-8").strip().split("\n")
        assert len(lines) == 3
        first = json.loads(lines[0])
        assert first["content"] == [{"type": "text", "text": "hello"}]
        # Assistant message unchanged
        second = json.loads(lines[1])
        assert second["content"] == [{"type": "text", "text": "hi"}]

    def test_dry_run_does_not_modify(self, tmp_path: Path):
        jsonl = tmp_path / "conv.jsonl"
        original = json.dumps({"role": "user", "content": "hello"}) + "\n"
        jsonl.write_text(original, encoding="utf-8")

        n = fix_file(jsonl, dry_run=True)
        assert n == 1
        assert jsonl.read_text(encoding="utf-8") == original
        assert not (tmp_path / "conv.jsonl.bak").exists()

    def test_no_backup_flag(self, tmp_path: Path):
        jsonl = tmp_path / "conv.jsonl"
        jsonl.write_text(
            json.dumps({"role": "user", "content": "hello"}) + "\n", encoding="utf-8"
        )

        fix_file(jsonl, no_backup=True)
        assert not (tmp_path / "conv.jsonl.bak").exists()

    def test_no_changes_needed(self, tmp_path: Path):
        jsonl = tmp_path / "conv.jsonl"
        record = {"role": "user", "content": [{"type": "text", "text": "ok"}]}
        jsonl.write_text(json.dumps(record) + "\n", encoding="utf-8")

        n = fix_file(jsonl)
        assert n == 0
        assert not (tmp_path / "conv.jsonl.bak").exists()


class TestMain:
    def test_processes_directory(self, tmp_path: Path):
        jsonl = tmp_path / "test.jsonl"
        jsonl.write_text(
            json.dumps({"role": "user", "content": "hi"}) + "\n", encoding="utf-8"
        )

        rc = main([str(tmp_path)])
        assert rc == 0

        parsed = json.loads(jsonl.read_text(encoding="utf-8").strip())
        assert parsed["content"] == [{"type": "text", "text": "hi"}]

    def test_no_files_found(self, tmp_path: Path):
        empty = tmp_path / "empty"
        empty.mkdir()
        rc = main([str(empty)])
        assert rc == 1

    def test_dry_run_flag(self, tmp_path: Path):
        jsonl = tmp_path / "test.jsonl"
        original = json.dumps({"role": "user", "content": "hi"}) + "\n"
        jsonl.write_text(original, encoding="utf-8")

        rc = main(["--dry-run", str(jsonl)])
        assert rc == 0
        assert jsonl.read_text(encoding="utf-8") == original
