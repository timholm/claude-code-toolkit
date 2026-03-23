#!/usr/bin/env bash
# context-brief: compact one-line context usage display for Claude Code
set -euo pipefail

# Color codes
RED='\033[0;31m'
YEL='\033[0;33m'
GRN='\033[0;32m'
DIM='\033[0;90m'
RST='\033[0m'

BAR_WIDTH=20

# Find the bridge file: explicit path, session env, or most recent
find_bridge_file() {
  if [[ -n "${1:-}" && -f "$1" ]]; then
    echo "$1"; return
  fi
  if [[ -n "${CLAUDE_SESSION_ID:-}" && -f "/tmp/claude-ctx-${CLAUDE_SESSION_ID}.json" ]]; then
    echo "/tmp/claude-ctx-${CLAUDE_SESSION_ID}.json"; return
  fi
  # Fall back to most recent bridge file
  local latest
  latest=$(ls -t /tmp/claude-ctx-*.json 2>/dev/null | head -1)
  if [[ -n "$latest" ]]; then
    echo "$latest"; return
  fi
  return 1
}

# Format token count (e.g. 128000 -> 128k, 1200000 -> 1.2M)
fmt_tokens() {
  local n=$1
  if (( n >= 1000000 )); then
    printf "%.1fM" "$(echo "scale=1; $n / 1000000" | bc)"
  elif (( n >= 1000 )); then
    printf "%.0fk" "$(echo "scale=0; $n / 1000" | bc)"
  else
    printf "%d" "$n"
  fi
}

main() {
  local bridge
  bridge=$(find_bridge_file "${1:-}") || { echo "No context bridge file found."; exit 1; }

  # Parse JSON (portable: use python if available, else basic grep)
  local used total
  if command -v python3 &>/dev/null; then
    read -r used total < <(python3 -c "
import json, sys
d = json.load(sys.stdin)
print(d.get('used', d.get('tokens_used', 0)), d.get('total', d.get('max_tokens', 0)))
" < "$bridge")
  else
    used=$(grep -o '"used"[[:space:]]*:[[:space:]]*[0-9]*' "$bridge" | grep -o '[0-9]*$')
    total=$(grep -o '"total"[[:space:]]*:[[:space:]]*[0-9]*' "$bridge" | grep -o '[0-9]*$')
  fi

  if [[ -z "$used" || -z "$total" || "$total" -eq 0 ]]; then
    echo "Invalid bridge file: missing used/total fields."; exit 1
  fi

  local pct=$(( used * 100 / total ))
  local remaining=$(( total - used ))
  local filled=$(( pct * BAR_WIDTH / 100 ))
  local empty=$(( BAR_WIDTH - filled ))

  # Pick color based on usage
  local color="$GRN"
  if (( pct >= 75 )); then color="$RED"
  elif (( pct >= 50 )); then color="$YEL"; fi

  # Build bar
  local bar=""
  for (( i = 0; i < filled; i++ )); do bar+="█"; done
  for (( i = 0; i < empty; i++ )); do bar+="░"; done

  printf "${color}[%s]${RST} %d%% used ${DIM}·${RST} %s remaining\n" \
    "$bar" "$pct" "$(fmt_tokens "$remaining")"
}

main "$@"
