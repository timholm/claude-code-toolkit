#!/usr/bin/env bash
# PostToolUse hook: maintains marker-file hygiene for permission-guard.
# Prunes stale marker files from expired sessions.
set -euo pipefail

cat > /dev/null  # consume stdin

find /tmp -maxdepth 1 -name '.claude-perm-guard-*' -mmin +1440 -delete 2>/dev/null || true
