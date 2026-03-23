#!/usr/bin/env bash
# Installs permission-guard hooks into Claude Code user settings.
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
SETTINGS="${HOME}/.claude/settings.json"

chmod +x "$DIR/permission-guard-pre.sh" "$DIR/permission-guard-post.sh"

mkdir -p "$(dirname "$SETTINGS")"
[ -f "$SETTINGS" ] || echo '{}' > "$SETTINGS"

PRE="bash ${DIR}/permission-guard-pre.sh"
POST="bash ${DIR}/permission-guard-post.sh"

jq --arg pre "$PRE" --arg post "$POST" '
  .hooks //= {} |
  .hooks.PreToolUse  = ((.hooks.PreToolUse  // []) + [{"matcher":"","hooks":[{"type":"command","command":$pre}]}]) |
  .hooks.PostToolUse = ((.hooks.PostToolUse // []) + [{"matcher":"","hooks":[{"type":"command","command":$post}]}])
' "$SETTINGS" > "${SETTINGS}.tmp" && mv "${SETTINGS}.tmp" "$SETTINGS"

echo "Installed permission-guard hooks into $SETTINGS"
