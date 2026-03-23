#!/bin/bash
set -e

mkdir -p ~/.claude/teams ~/.claude/tasks ~/.claude/objectives

# Copy default configs if not already customized
if [ -d /etc/claude-config ]; then
  [ ! -f ~/.claude/CLAUDE.md ] && cp /etc/claude-config/CLAUDE.md ~/.claude/CLAUDE.md 2>/dev/null && echo "Installed CLAUDE.md" || true
  [ ! -f ~/.claude/settings.json ] && cp /etc/claude-config/settings.json ~/.claude/settings.json 2>/dev/null && echo "Installed settings.json" || true
fi

echo "=== Workcenter Orchestrator ==="
echo "  Web terminal: http://<node-ip>:30802"
echo "  kubectl exec: kubectl exec -it -n claude-agents deploy/orchestrator -- bash"
echo "  Run 'claude' to authenticate and start"
echo ""

# ttyd web terminal (foreground, keeps pod alive)
exec ttyd -p 7681 -W bash
