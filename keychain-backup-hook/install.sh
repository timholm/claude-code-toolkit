#!/usr/bin/env bash
# Install keychain backup/restore as Claude Code session hooks
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SETTINGS_DIR="$HOME/.claude"
SETTINGS_FILE="$SETTINGS_DIR/settings.json"

# Ensure scripts are executable
chmod +x "$SCRIPT_DIR/keychain-backup.sh" "$SCRIPT_DIR/keychain-restore.sh"

BACKUP_CMD="$SCRIPT_DIR/keychain-backup.sh"
RESTORE_CMD="$SCRIPT_DIR/keychain-restore.sh"

mkdir -p "$SETTINGS_DIR"

# Build hooks JSON fragment
HOOKS=$(cat <<EOF
{
  "hooks": {
    "SessionStart": [
      {
        "type": "command",
        "command": "$BACKUP_CMD"
      }
    ],
    "SessionEnd": [
      {
        "type": "command",
        "command": "$RESTORE_CMD"
      }
    ]
  }
}
EOF
)

if [[ ! -f "$SETTINGS_FILE" ]]; then
  echo "$HOOKS" > "$SETTINGS_FILE"
  echo "Created $SETTINGS_FILE with keychain backup hooks."
  exit 0
fi

# Check if hooks are already installed
if grep -q "keychain-backup.sh" "$SETTINGS_FILE" 2>/dev/null; then
  echo "Hooks already installed in $SETTINGS_FILE."
  exit 0
fi

# Merge into existing settings using python (available on macOS)
python3 -c "
import json, sys

with open('$SETTINGS_FILE') as f:
    settings = json.load(f)

hooks = settings.setdefault('hooks', {})
start = hooks.setdefault('SessionStart', [])
end = hooks.setdefault('SessionEnd', [])

start.append({'type': 'command', 'command': '$BACKUP_CMD'})
end.append({'type': 'command', 'command': '$RESTORE_CMD'})

with open('$SETTINGS_FILE', 'w') as f:
    json.dump(settings, f, indent=2)
    f.write('\n')
"

echo "Installed keychain backup hooks in $SETTINGS_FILE."
