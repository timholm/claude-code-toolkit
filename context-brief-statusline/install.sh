#!/usr/bin/env bash
# Install context-brief as a statusLine command for Claude Code
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="${HOME}/.local/bin"

mkdir -p "$INSTALL_DIR"
cp "$SCRIPT_DIR/context-brief.sh" "$INSTALL_DIR/context-brief"
chmod +x "$INSTALL_DIR/context-brief"

echo "Installed context-brief to $INSTALL_DIR/context-brief"

# Check if install dir is in PATH
if ! echo "$PATH" | tr ':' '\n' | grep -qx "$INSTALL_DIR"; then
  echo "Note: Add $INSTALL_DIR to your PATH if not already present."
fi
