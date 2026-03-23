#!/usr/bin/env bash
# multiline-statusline.sh - Wrapper for Claude Code statusLine commands that
# preserves multi-line output by truncating each line independently to the
# terminal width instead of concatenating everything into one line.
#
# Usage:
#   multiline-statusline.sh <command> [args...]
#   <command> [args...] | multiline-statusline.sh

set -euo pipefail

get_terminal_width() {
  local width
  width=$(tput cols 2>/dev/null) || width=80
  printf '%d' "$width"
}

truncate_lines() {
  local width
  width=$(get_terminal_width)

  while IFS= read -r line || [[ -n "$line" ]]; do
    if (( ${#line} > width )); then
      printf '%s\n' "${line:0:$width}"
    else
      printf '%s\n' "$line"
    fi
  done
}

if [[ $# -gt 0 ]]; then
  "$@" | truncate_lines
else
  truncate_lines
fi
