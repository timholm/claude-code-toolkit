#!/usr/bin/env bash
# Install the work-checkpoint PostToolUse hook into Claude Code settings.
#
# Usage:
#   ./install.sh          # install to project settings (.claude/settings.json)
#   ./install.sh --global # install to user settings (~/.claude/settings.json)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
HOOK_SCRIPT="$SCRIPT_DIR/work_checkpoint.py"

if [ ! -f "$HOOK_SCRIPT" ]; then
    echo "Error: work_checkpoint.py not found at $HOOK_SCRIPT" >&2
    exit 1
fi

if [[ "${1:-}" == "--global" ]]; then
    SETTINGS_DIR="$HOME/.claude"
    SETTINGS_FILE="$SETTINGS_DIR/settings.json"
    echo "Installing hook globally to $SETTINGS_FILE"
else
    SETTINGS_DIR=".claude"
    SETTINGS_FILE="$SETTINGS_DIR/settings.json"
    echo "Installing hook to project settings at $SETTINGS_FILE"
fi

mkdir -p "$SETTINGS_DIR"

HOOK_ENTRY=$(cat <<EOF
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Write|Edit",
        "command": "python3 $HOOK_SCRIPT"
      }
    ]
  }
}
EOF
)

if [ -f "$SETTINGS_FILE" ]; then
    if command -v python3 &>/dev/null; then
        python3 -c "
import json, sys

with open('$SETTINGS_FILE') as f:
    settings = json.load(f)

hook = {
    'matcher': 'Write|Edit',
    'command': 'python3 $HOOK_SCRIPT'
}

hooks = settings.setdefault('hooks', {})
post_hooks = hooks.setdefault('PostToolUse', [])

# Avoid duplicates
for existing in post_hooks:
    if 'work_checkpoint' in existing.get('command', ''):
        print('Hook already installed.')
        sys.exit(0)

post_hooks.append(hook)

with open('$SETTINGS_FILE', 'w') as f:
    json.dump(settings, f, indent=2)
    f.write('\n')

print('Hook added to existing settings.')
"
    else
        echo "Error: python3 is required to merge into existing settings." >&2
        exit 1
    fi
else
    echo "$HOOK_ENTRY" > "$SETTINGS_FILE"
    echo "Created $SETTINGS_FILE with hook configuration."
fi
