#!/usr/bin/env bash
# install.sh - Install context-image-tracker as a Claude Code statusLine command
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
DEST_DIR="$HOME/.claude/scripts"
DEST="$DEST_DIR/context-image-tracker.sh"
SETTINGS="$HOME/.claude/settings.json"

# Require jq for settings modification
if ! command -v jq &>/dev/null; then
  echo "Error: jq is required. Install it with: brew install jq (macOS) or apt install jq (Linux)"
  exit 1
fi

# Copy script to ~/.claude/scripts/
mkdir -p "$DEST_DIR"
cp "$SCRIPT_DIR/context-image-tracker.sh" "$DEST"
chmod +x "$DEST"
echo "Installed script to $DEST"

# Add statusLine config to settings.json
if [[ -f "$SETTINGS" ]]; then
  existing=$(jq -r '.statusLine.command // empty' "$SETTINGS" 2>/dev/null)
  if [[ -n "$existing" ]]; then
    echo "Warning: statusLine already configured as: $existing"
    read -rp "Overwrite? [y/N] " confirm
    [[ "$confirm" != [yY] ]] && echo "Aborted." && exit 0
  fi
  tmp=$(mktemp)
  jq --arg cmd "$DEST" '.statusLine = {"type": "command", "command": $cmd}' "$SETTINGS" > "$tmp"
  mv "$tmp" "$SETTINGS"
else
  mkdir -p "$(dirname "$SETTINGS")"
  jq -n --arg cmd "$DEST" '{"statusLine": {"type": "command", "command": $cmd}}' > "$SETTINGS"
fi

echo "Configured statusLine in $SETTINGS"
echo "Restart Claude Code to activate the image tracker."
