#!/usr/bin/env bash
# install.sh — Register db-migrate-guard as a Claude Code PreToolUse hook.
#
# Usage:
#   bash install.sh          # install to project settings (.claude/settings.json)
#   bash install.sh --global # install to user settings (~/.claude/settings.json)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOK_PATH="$SCRIPT_DIR/db-migrate-guard.sh"

if [[ ! -f "$HOOK_PATH" ]]; then
  echo "Error: db-migrate-guard.sh not found in $SCRIPT_DIR" >&2
  exit 1
fi

chmod +x "$HOOK_PATH"

# Determine settings file location
if [[ "${1:-}" == "--global" ]]; then
  SETTINGS_DIR="$HOME/.claude"
  SETTINGS_FILE="$SETTINGS_DIR/settings.json"
  echo "Installing db-migrate-guard hook globally..."
else
  SETTINGS_DIR=".claude"
  SETTINGS_FILE="$SETTINGS_DIR/settings.json"
  echo "Installing db-migrate-guard hook for this project..."
fi

mkdir -p "$SETTINGS_DIR"

# Build the hook entry
HOOK_ENTRY=$(cat <<ENTRY
{
  "type": "command",
  "event": "PreToolUse",
  "command": "$HOOK_PATH",
  "timeout": 5000
}
ENTRY
)

# Merge into existing settings
if command -v jq &>/dev/null; then
  if [[ -f "$SETTINGS_FILE" ]]; then
    existing=$(cat "$SETTINGS_FILE")
  else
    existing='{}'
  fi

  echo "$existing" | jq --argjson hook "$HOOK_ENTRY" '
    .hooks //= {} |
    .hooks.PreToolUse //= [] |
    if (.hooks.PreToolUse | map(.command) | index("'"$HOOK_PATH"'")) then .
    else .hooks.PreToolUse += [$hook]
    end
  ' > "$SETTINGS_FILE"
else
  # Fallback without jq: write a minimal settings file if none exists
  if [[ -f "$SETTINGS_FILE" ]]; then
    echo "Warning: jq not found. Please add the hook manually to $SETTINGS_FILE" >&2
    echo "Hook entry:"
    echo "$HOOK_ENTRY"
    exit 1
  fi

  cat > "$SETTINGS_FILE" <<SETTINGS
{
  "hooks": {
    "PreToolUse": [
      $HOOK_ENTRY
    ]
  }
}
SETTINGS
fi

echo "Done. Hook installed at: $SETTINGS_FILE"
