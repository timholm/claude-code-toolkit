#!/usr/bin/env bash
# nested-config-guard.sh — SessionStart hook for Claude Code
# Warns when CWD is inside ~/.claude/ to prevent nested config directories.
# See: https://github.com/anthropics/claude-code/issues/37517

set -euo pipefail

CLAUDE_CONFIG_DIR="${HOME}/.claude"

# Resolve CWD to an absolute path (handle symlinks)
current_dir="$(pwd -P)"
config_dir="$(cd "$CLAUDE_CONFIG_DIR" 2>/dev/null && pwd -P)" || config_dir="$CLAUDE_CONFIG_DIR"

# Check if CWD is the config dir itself or a subdirectory of it
case "$current_dir" in
    "$config_dir"|"$config_dir"/*)
        cat >&2 <<'WARNING'

╔══════════════════════════════════════════════════════════════╗
║  ⚠  WARNING: Running Claude Code inside ~/.claude/          ║
║                                                              ║
║  This can create a nested ~/.claude/.claude/ directory,      ║
║  saving project settings to the wrong location.              ║
║                                                              ║
║  Please change to a project directory first:                 ║
║    cd ~/my-project && claude                                 ║
╚══════════════════════════════════════════════════════════════╝

WARNING
        ;;
esac
