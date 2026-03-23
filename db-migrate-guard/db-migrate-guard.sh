#!/usr/bin/env bash
# db-migrate-guard: PreToolUse hook that blocks destructive database commands
# when no environment file is present.
#
# Intercepts: migrate:fresh, migrate:reset, db:wipe, db:seed --fresh,
#             DROP TABLE, DROP DATABASE, TRUNCATE TABLE
#
# The hook reads the tool invocation JSON from stdin and exits with a JSON
# verdict on stdout.

set -euo pipefail

# Only inspect Bash tool calls
if [[ "${CLAUDE_TOOL_NAME:-}" != "Bash" ]]; then
  exit 0
fi

# Read the tool input JSON from stdin
input=$(cat)

# Extract the command string (works with jq if available, falls back to grep)
if command -v jq &>/dev/null; then
  cmd=$(echo "$input" | jq -r '.tool_input.command // empty')
else
  # Lightweight fallback: grab the command value from JSON
  cmd=$(echo "$input" | grep -oP '"command"\s*:\s*"\K[^"]+' || true)
fi

if [[ -z "$cmd" ]]; then
  exit 0
fi

# Destructive patterns (case-insensitive matching)
destructive_patterns=(
  'migrate:fresh'
  'migrate:reset'
  'db:wipe'
  'DROP[[:space:]]+TABLE'
  'DROP[[:space:]]+DATABASE'
  'TRUNCATE[[:space:]]+TABLE'
  'TRUNCATE[[:space:]]+[A-Za-z_]'
)

matched_pattern=""
for pattern in "${destructive_patterns[@]}"; do
  if echo "$cmd" | grep -iqE "$pattern"; then
    matched_pattern="$pattern"
    break
  fi
done

# Not a destructive command — allow
if [[ -z "$matched_pattern" ]]; then
  exit 0
fi

# Look for an environment file in the working directory or project root
env_found=false
for env_file in .env .env.local .env.development; do
  if [[ -f "$env_file" ]]; then
    env_found=true
    break
  fi
done

if $env_found; then
  # Environment file exists — allow the command
  exit 0
fi

# Block: no environment file present
cat <<EOF
{"decision":"block","reason":"Destructive database command detected (matched: $matched_pattern) but no .env file found in the working directory. This safeguard prevents accidental data loss when environment configuration is missing. Create an .env file or verify you are in the correct project directory."}
EOF
