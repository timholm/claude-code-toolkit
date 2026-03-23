# context-brief-statusline

Compact one-line context usage display for Claude Code.

Reads the context bridge file at `/tmp/claude-ctx-{session_id}.json` and shows a color-coded progress bar with used percentage and remaining tokens.

## Output

```
[████████░░░░░░░░░░░░] 40% used · 120k remaining
```

- **Green:** < 50% used
- **Yellow:** 50–75% used
- **Red:** > 75% used

## Usage

```bash
# Auto-detect session (uses $CLAUDE_SESSION_ID or most recent bridge file)
./context-brief.sh

# Explicit bridge file path
./context-brief.sh /tmp/claude-ctx-abc123.json
```

## Install

```bash
bash install.sh
```

This copies `context-brief` to `~/.local/bin/`. Then run `context-brief` from anywhere.

## Bridge File Format

The script expects a JSON file with `used` and `total` token counts:

```json
{
  "used": 52000,
  "total": 200000
}
```
