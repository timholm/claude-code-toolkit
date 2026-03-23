#!/usr/bin/env bash
# SessionEnd hook: restore Claude Code Keychain credential if it was deleted
set -euo pipefail

SERVICE="${CLAUDE_KEYCHAIN_SERVICE:-claude.ai}"
BACKUP_DIR="${TMPDIR:-/tmp}/claude-keychain-backup-$(id -u)"
BACKUP_ACCT="$BACKUP_DIR/acct"
BACKUP_PASS="$BACKUP_DIR/pass"

# No backup means nothing to restore
[[ -f "$BACKUP_ACCT" && -f "$BACKUP_PASS" ]] || exit 0

ACCOUNT=$(cat "$BACKUP_ACCT")
PASSWORD=$(cat "$BACKUP_PASS")

# Restore only if the credential was deleted during the session
if ! security find-generic-password -s "$SERVICE" -w &>/dev/null; then
  security add-generic-password -s "$SERVICE" -a "$ACCOUNT" -w "$PASSWORD"
fi

# Clean up backup files
rm -f "$BACKUP_ACCT" "$BACKUP_PASS"
rmdir "$BACKUP_DIR" 2>/dev/null || true
