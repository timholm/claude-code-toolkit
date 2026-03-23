# jsonl-content-fixer

Fix JSONL conversation files where voice-dictated user messages are stored as plain strings instead of content arrays.

## Problem

Voice-dictated messages sometimes get stored as:

```json
{"role": "user", "content": "hello"}
```

instead of the expected format:

```json
{"role": "user", "content": [{"type": "text", "text": "hello"}]}
```

This causes context compaction to break message alternation and corrupt conversations.

## Usage

```bash
# Fix a single file (creates .bak backup)
python jsonl_fixer.py conversation.jsonl

# Fix all .jsonl files in a directory
python jsonl_fixer.py ~/.claude/conversations/

# Preview changes without modifying files
python jsonl_fixer.py --dry-run ~/.claude/conversations/

# Skip backup creation
python jsonl_fixer.py --no-backup conversation.jsonl
```

## Development

```bash
# Run tests
make test

# Run linter
make lint
```
