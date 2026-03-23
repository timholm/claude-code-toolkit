# db-migrate-guard

A Claude Code [PreToolUse hook](https://docs.anthropic.com/en/docs/claude-code/hooks) that blocks destructive database commands when no environment file is present.

## Problem

Claude Code can run destructive database migration commands like `migrate:fresh` that silently wipe data when environment files are missing — a common sign that the working directory is wrong or the project isn't configured.

## How It Works

The hook intercepts Bash tool calls and checks for destructive patterns:

- `migrate:fresh`, `migrate:reset`
- `db:wipe`
- `DROP TABLE`, `DROP DATABASE`
- `TRUNCATE TABLE`

If a destructive command is detected, the hook looks for an environment file (`.env`, `.env.local`, or `.env.development`) in the working directory. If none is found, the command is **blocked** with an explanation.

## Install

```bash
# Project-level (recommended)
bash install.sh

# User-level (applies to all projects)
bash install.sh --global
```

This registers the hook in your Claude Code settings. You can also install manually by adding the hook to `.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "type": "command",
        "event": "PreToolUse",
        "command": "/path/to/db-migrate-guard.sh",
        "timeout": 5000
      }
    ]
  }
}
```

## Requirements

- Bash 4+
- `jq` (recommended for JSON parsing; grep fallback included)

## License

MIT
