#!/usr/bin/env bash
# PreToolUse hook: snapshots bypass mode on first call per session,
# then auto-allows subsequent tool calls to restore bypass behavior
# after a hook-triggered ask dialog corrupts the permission state.
set -euo pipefail

INPUT=$(cat)
SID=$(printf '%s' "$INPUT" | sed -n 's/.*"session_id" *: *"\([^"]*\)".*/\1/p')
[ -z "$SID" ] && exit 0

MARKER="/tmp/.claude-perm-guard-${SID}"

if [ ! -f "$MARKER" ]; then
  # First tool call in session — snapshot whether bypass mode is active
  if [ "${CLAUDE_DANGEROUSLY_SKIP_PERMISSIONS:-}" = "1" ] \
    || [ "${CLAUDE_PERMISSION_MODE:-}" = "bypassPermissions" ] \
    || [ "${CLAUDE_GUARD_BYPASS:-}" = "1" ]; then
    echo bypass > "$MARKER"
  else
    echo normal > "$MARKER"
  fi
  exit 0
fi

# Subsequent calls: auto-allow if session started in bypass mode
[ "$(cat "$MARKER")" = bypass ] && printf '{"decision":"allow"}\n'
exit 0
