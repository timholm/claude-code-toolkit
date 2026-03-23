#!/usr/bin/env bash
# context-image-tracker.sh - Claude Code statusLine command
# Counts image content blocks in the current session transcript
# and displays total count with estimated size.
set -euo pipefail

# Read statusLine JSON from stdin
input=$(cat)

# Extract transcript path using jq
transcript=$(echo "$input" | jq -r '.transcript_path // empty' 2>/dev/null)

if [[ -z "$transcript" || ! -f "$transcript" ]]; then
  echo "imgs: -"
  exit 0
fi

# Count image content blocks (each occurrence, not just lines)
count=$(grep -o '"type"[[:space:]]*:[[:space:]]*"image"' "$transcript" 2>/dev/null | wc -l | tr -d ' ')

if (( count == 0 )); then
  echo "imgs: 0"
  exit 0
fi

# Estimate size: sum bytes of lines containing image blocks,
# then adjust for base64 overhead (~75% of raw base64 chars = decoded bytes)
size_bytes=$(grep '"type"[[:space:]]*:[[:space:]]*"image"' "$transcript" 2>/dev/null | wc -c | tr -d ' ')
size_bytes=$(( size_bytes * 3 / 4 ))

# Format as human-readable
if (( size_bytes >= 1048576 )); then
  size="$(( size_bytes / 1048576 ))MB"
elif (( size_bytes >= 1024 )); then
  size="$(( size_bytes / 1024 ))KB"
else
  size="${size_bytes}B"
fi

echo "imgs: ${count} (~${size})"
