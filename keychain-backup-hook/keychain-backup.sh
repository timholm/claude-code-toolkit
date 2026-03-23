#!/usr/bin/env bash
# SessionStart hook: back up Claude Code Keychain credential
# Prevents CLAUDE_CODE_OAUTH_TOKEN env var from causing credential deletion on exit
set -euo pipefail

# Only act when the env var override is set
[[ -z "${CLAUDE_CODE_OAUTH_TOKEN:-}" ]] && exit 0

SERVICE="${CLAUDE_KEYCHAIN_SERVICE:-claude.ai}"
BACKUP_DIR="${TMPDIR:-/tmp}/claude-keychain-backup-$(id -u)"
BACKUP_ACCT="$BACKUP_DIR/acct"
BACKUP_PASS="$BACKUP_DIR/pass"

# Read the existing keychain entry; exit silently if none exists
PASSWORD=$(security find-generic-password -s "$SERVICE" -w 2>/dev/null) || exit 0

ACCOUNT=$(security find-generic-password -s "$SERVICE" 2>/dev/null \
  | grep '"acct"' | sed 's/.*<blob>="//;s/"$//') || exit 0

[[ -z "$PASSWORD" || -z "$ACCOUNT" ]] && exit 0

# Write backup with restrictive permissions
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
printf '%s' "$ACCOUNT" > "$BACKUP_ACCT"
printf '%s' "$PASSWORD" > "$BACKUP_PASS"
chmod 600 "$BACKUP_ACCT" "$BACKUP_PASS"
