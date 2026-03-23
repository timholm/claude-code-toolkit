#!/usr/bin/env bash
# install.sh — Adds nested-config-guard as a SessionStart hook in Claude Code settings.
set -euo pipefail

SETTINGS_FILE="${HOME}/.claude/settings.json"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd -P)"
HOOK_CMD="bash ${SCRIPT_DIR}/nested-config-guard.sh"

# Ensure settings directory exists
mkdir -p "$(dirname "$SETTINGS_FILE")"

# Create settings file if missing
if [ ! -f "$SETTINGS_FILE" ]; then
    echo '{}' > "$SETTINGS_FILE"
fi

# Check if jq is available
if ! command -v jq &>/dev/null; then
    echo "Error: jq is required but not installed." >&2
    echo "Install it with: brew install jq (macOS) or apt install jq (Linux)" >&2
    exit 1
fi

# Check if the hook already exists
if jq -e '.hooks.SessionStart[]? | select(.command == "'"$HOOK_CMD"'")' "$SETTINGS_FILE" &>/dev/null; then
    echo "Hook already installed in $SETTINGS_FILE"
    exit 0
fi

# Add the SessionStart hook
jq --arg cmd "$HOOK_CMD" '
  .hooks //= {} |
  .hooks.SessionStart //= [] |
  .hooks.SessionStart += [{"command": $cmd}]
' "$SETTINGS_FILE" > "${SETTINGS_FILE}.tmp" && mv "${SETTINGS_FILE}.tmp" "$SETTINGS_FILE"

echo "Installed nested-config-guard hook in $SETTINGS_FILE"
