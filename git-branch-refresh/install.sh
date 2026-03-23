#!/usr/bin/env bash
# install.sh — Install the git-branch-refresh SessionStart hook into
# Claude Code user settings (~/.claude/settings.json).

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
HOOK_SCRIPT="$SCRIPT_DIR/git-branch-refresh.sh"
SETTINGS_DIR="$HOME/.claude"
SETTINGS_FILE="$SETTINGS_DIR/settings.json"

# Ensure the hook script is executable
chmod +x "$HOOK_SCRIPT"

# Create settings directory if it doesn't exist
mkdir -p "$SETTINGS_DIR"

# Create settings file with empty object if it doesn't exist
if [ ! -f "$SETTINGS_FILE" ]; then
  printf '{}\n' > "$SETTINGS_FILE"
fi

# Build the hook entry
HOOK_ENTRY=$(cat <<EOF
{
  "type": "command",
  "command": "$HOOK_SCRIPT"
}
EOF
)

# Use a helper to merge the hook into settings.json.
# Requires jq; check for it first.
if ! command -v jq &>/dev/null; then
  echo "Error: jq is required but not installed." >&2
  echo "Install it with: brew install jq  (macOS) or apt-get install jq  (Linux)" >&2
  exit 1
fi

# Check if the hook is already installed
EXISTING=$(jq -r \
  --arg cmd "$HOOK_SCRIPT" \
  '.hooks.SessionStart // [] | map(select(.command == $cmd)) | length' \
  "$SETTINGS_FILE" 2>/dev/null || echo "0")

if [ "$EXISTING" != "0" ]; then
  echo "Hook is already installed in $SETTINGS_FILE"
  exit 0
fi

# Add the hook entry to the SessionStart array
jq --arg cmd "$HOOK_SCRIPT" \
  '.hooks.SessionStart = ((.hooks.SessionStart // []) + [{"type": "command", "command": $cmd}])' \
  "$SETTINGS_FILE" > "$SETTINGS_FILE.tmp" \
  && mv "$SETTINGS_FILE.tmp" "$SETTINGS_FILE"

echo "Installed git-branch-refresh hook into $SETTINGS_FILE"
echo "The status line will update with your current git branch on each session start."
