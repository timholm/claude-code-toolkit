# context-image-tracker

A Claude Code statusLine command that tracks how many images are loaded in your conversation context and estimates their total size.

## Problem

Images accumulate silently in conversation context and can trigger dimension limit errors at low context usage percentages, with no visibility into how many images are present.

## Installation

```bash
bash install.sh
```

This copies the tracker script to `~/.claude/scripts/` and configures it as your statusLine command in `~/.claude/settings.json`.

**Requires:** [jq](https://jqlang.github.io/jq/)

### Manual setup

1. Copy `context-image-tracker.sh` somewhere on your PATH and make it executable
2. Add to `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "/path/to/context-image-tracker.sh"
  }
}
```

3. Restart Claude Code

## Output

The status line displays:

| State | Output |
|-------|--------|
| No session found | `imgs: -` |
| No images | `imgs: 0` |
| Images present | `imgs: 3 (~1MB)` |

The size estimate is approximate, derived from the raw byte length of transcript lines containing image blocks.

## How it works

The script reads JSON from stdin (provided by Claude Code's statusLine system), extracts the `transcript_path`, then:

1. Counts occurrences of `"type": "image"` content blocks in the session JSONL file
2. Estimates total image size from matching line lengths, adjusted for base64 encoding overhead
3. Outputs a compact summary string
