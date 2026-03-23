# permission-mode-restore

Workaround for [claude-code#37420](https://github.com/anthropics/claude-code/issues/37420): bypass permission mode is permanently lost after a PreToolUse hook returns an `ask` decision and the user approves.

## How it works

- **permission-guard-pre.sh** (PreToolUse): On the first tool call of a session, snapshots whether bypass mode is active into a marker file. On all subsequent calls, if the marker indicates bypass was active, emits `{"decision":"allow"}` to restore auto-approval.
- **permission-guard-post.sh** (PostToolUse): Prunes stale marker files from expired sessions (older than 24 hours).

## Install

```bash
bash install.sh
```

Requires `jq`. Adds both hooks to `~/.claude/settings.json`.

## Bypass detection

The pre-hook detects bypass mode via any of these environment variables:

| Variable | Value |
|---|---|
| `CLAUDE_DANGEROUSLY_SKIP_PERMISSIONS` | `1` |
| `CLAUDE_PERMISSION_MODE` | `bypassPermissions` |
| `CLAUDE_GUARD_BYPASS` | `1` |

Set `CLAUDE_GUARD_BYPASS=1` explicitly if the automatic detection does not work in your environment.
