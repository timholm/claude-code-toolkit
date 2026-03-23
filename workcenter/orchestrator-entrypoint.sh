#!/bin/bash
set -e

# Copy credentials from mounted secret to where Claude Code expects them
# Claude Code in containers without keychain uses the credentials file
CRED_DIR="/home/claude/.claude"
mkdir -p "$CRED_DIR"

if [ -f /secrets/claude/credentials ]; then
  # Write credentials in the format Claude Code expects
  # The file is read by the SDK when keychain is unavailable
  mkdir -p "$CRED_DIR"
  cp /secrets/claude/credentials "$CRED_DIR/.credentials.json"
  echo "Claude credentials loaded from secret"
else
  echo "WARNING: No credentials mounted at /secrets/claude/credentials"
  echo "Run 'claude login' interactively or mount the claude-credentials secret"
fi

# Copy settings if they exist
if [ -f /config/claude/settings.json ]; then
  cp /config/claude/settings.json "$CRED_DIR/settings.json"
fi

# Default: run claude in headless mode
# Override CMD to run specific prompts
exec "$@"
