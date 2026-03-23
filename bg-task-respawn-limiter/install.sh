#!/usr/bin/env bash
# install.sh - Install bg-task-limiter as a Claude Code PreToolUse hook

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
HOOK_SCRIPT="$SCRIPT_DIR/bg-task-limiter.sh"

if ! command -v jq &>/dev/null; then
    echo "Error: jq is required. Install it with: brew install jq (macOS) or apt install jq (Linux)" >&2
    exit 1
fi

chmod +x "$HOOK_SCRIPT"

SETTINGS_DIR="$HOME/.claude"
SETTINGS_FILE="$SETTINGS_DIR/settings.json"

mkdir -p "$SETTINGS_DIR"

if [ ! -f "$SETTINGS_FILE" ]; then
    echo '{}' > "$SETTINGS_FILE"
fi

HOOK_ENTRY=$(jq -n --arg cmd "$HOOK_SCRIPT" '{
    matcher: "Bash",
    hooks: [{ type: "command", command: $cmd }]
}')

UPDATED=$(jq --argjson hook "$HOOK_ENTRY" '
    .hooks //= {} |
    .hooks.PreToolUse //= [] |
    if (.hooks.PreToolUse | map(select(.hooks[]?.command == $hook.hooks[0].command)) | length) > 0
    then .
    else .hooks.PreToolUse += [$hook]
    end
' "$SETTINGS_FILE")

echo "$UPDATED" > "$SETTINGS_FILE"

cat <<EOF
bg-task-limiter installed successfully.

  Hook script: $HOOK_SCRIPT
  Settings:    $SETTINGS_FILE

Configuration (environment variables):
  BG_TASK_MAX_RESPAWNS   max spawns per pattern   (default: 5)
  BG_TASK_WINDOW_SECONDS sliding window in seconds (default: 300)
  BG_TASK_LOG_FILE       incident log path         (default: /tmp/claude-bg-task-limiter.log)
EOF
