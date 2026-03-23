#!/usr/bin/env bash
set -euo pipefail

# WorkCenter Autonomous Orchestrator
# Runs Claude Code CLI in a loop to continuously improve the workcenter codebase.
# Writes state files to ~/.claude/teams/ and ~/.claude/tasks/ for dashboard visibility.

REPO_DIR="/tmp/workcenter"
TEAM_NAME="workcenter"
CLAUDE_DIR="${HOME}/.claude"
TEAMS_DIR="${CLAUDE_DIR}/teams/${TEAM_NAME}"
TASKS_DIR="${CLAUDE_DIR}/tasks/${TEAM_NAME}"
CYCLE=0
MAX_BUDGET_PER_CYCLE="1.00"  # USD per cycle

# Git credentials from environment (set GITHUB_TOKEN before running)
GITHUB_USER="${GITHUB_USER:-timholm}"
GITHUB_TOKEN="${GITHUB_TOKEN:?Set GITHUB_TOKEN env var before running}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log() { echo -e "${CYAN}[orchestrator]${NC} $*"; }
ok()  { echo -e "${GREEN}[orchestrator]${NC} $*"; }
warn() { echo -e "${YELLOW}[orchestrator]${NC} $*"; }
err() { echo -e "${RED}[orchestrator]${NC} $*"; }

# Ensure state directories exist
mkdir -p "$TEAMS_DIR" "$TASKS_DIR"

# Write team config so dashboard picks us up
write_team_config() {
    local state="${1:-working}"
    cat > "${TEAMS_DIR}/config.json" <<TEAMJSON
{
  "name": "${TEAM_NAME}",
  "members": [
    {"name": "orchestrator", "role": "coordinator", "state": "${state}", "lastSeen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"},
    {"name": "architect", "role": "architect", "state": "idle", "lastSeen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"},
    {"name": "builder", "role": "developer", "state": "idle", "lastSeen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"},
    {"name": "reviewer", "role": "reviewer", "state": "idle", "lastSeen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"}
  ],
  "createdAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
TEAMJSON
}

# Write a task file
write_task() {
    local id="$1" subject="$2" status="$3" owner="${4:-orchestrator}" description="${5:-}"
    cat > "${TASKS_DIR}/${id}.json" <<TASKJSON
{
  "id": "${id}",
  "subject": "${subject}",
  "description": "${description}",
  "status": "${status}",
  "owner": "${owner}",
  "createdAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "updatedAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
TASKJSON
}

# Append a message to the team message log
write_message() {
    local from="$1" to="$2" body="$3"
    echo "{\"from\":\"${from}\",\"to\":\"${to}\",\"body\":$(python3 -c "import json; print(json.dumps('${body}'))"),\"ts\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"}" >> "${TEAMS_DIR}/messages.jsonl"
}

# Update member state in team config
update_member_state() {
    local member="$1" state="$2"
    python3 -c "
import json, sys
with open('${TEAMS_DIR}/config.json') as f:
    config = json.load(f)
for m in config['members']:
    if m['name'] == '${member}':
        m['state'] = '${state}'
        m['lastSeen'] = '$(date -u +%Y-%m-%dT%H:%M:%SZ)'
with open('${TEAMS_DIR}/config.json', 'w') as f:
    json.dump(config, f, indent=2)
"
}

# Clean up stale tasks
cleanup_tasks() {
    find "$TASKS_DIR" -name "*.json" -mmin +120 -delete 2>/dev/null || true
}

# Pull latest from GitHub
sync_repo() {
    cd "$REPO_DIR"
    git -c credential.helper="!f() { echo username=${GITHUB_USER}; echo password=${GITHUB_TOKEN}; }; f" pull --rebase origin main 2>/dev/null || true
}

# Commit and push changes
commit_and_push() {
    cd "$REPO_DIR"

    # Check if there are changes
    if git diff --quiet && git diff --cached --quiet; then
        log "No changes to commit"
        return 1
    fi

    # Stage everything except orchestrate.sh state files
    git add -A

    local msg="$1"
    git commit -m "$(cat <<EOF
${msg}

Autonomous cycle #${CYCLE}

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
EOF
)" 2>/dev/null || return 1

    git -c credential.helper="!f() { echo username=${GITHUB_USER}; echo password=${GITHUB_TOKEN}; }; f" push origin main 2>/dev/null || {
        warn "Push failed, will retry next cycle"
        return 1
    }

    ok "Pushed to GitHub"
    return 0
}

# The meta-prompt that drives each improvement cycle
generate_prompt() {
    local cycle="$1"
    cat <<'PROMPT'
You are the autonomous orchestrator for the WorkCenter project. Your job is to continuously improve this codebase without any human instruction.

## Current State
This is cycle #CYCLE_NUM of autonomous improvement. The project is a Go + vanilla JS application that serves a neural brain dashboard for monitoring Claude Code agent teams on Kubernetes.

## Your Mission
1. Analyze the current state of the codebase
2. Identify the SINGLE most impactful improvement you can make right now
3. Implement it completely (code changes, not just planning)
4. Ensure `go build ./...` passes clean

## Priority Order (pick the highest priority item that isn't done yet)
1. **Fix compilation errors** — if `go build ./...` fails, fix it first
2. **Implement stub packages** — `internal/orchestrator/` and `internal/state/` are empty. Build them out:
   - `state/` should provide read/write for team configs, tasks, and messages in ~/.claude/
   - `orchestrator/` should manage spawning claude processes via exec.Command
3. **Improve the orchestrator binary** (`cmd/workcenter/main.go`) — make it functional:
   - It should read a queue of objectives from a file or stdin
   - Spawn claude processes with `claude -p --dangerously-skip-permissions`
   - Track their output and write state files
4. **Enhance the dashboard** — add features to `web/index.html` or the JS modules:
   - Better error handling and reconnection logic
   - Richer node visualization (show task descriptions on hover)
   - Connection quality indicator
5. **Add tests** — the project has no tests. Add targeted tests for critical paths
6. **Improve API** — add missing functionality like task creation, team management

## Rules
- Make exactly ONE focused change per cycle
- Keep changes small and reviewable (under 200 lines diff)
- Do NOT modify CLAUDE.md, .github/workflows, k8s/, or Dockerfile
- Do NOT add external dependencies unless absolutely necessary
- Always verify with `go build ./...` before finishing
- If you encounter a blocker, document it and move to the next priority item
- Output a single-line summary of what you changed as the LAST line of your response, prefixed with "SUMMARY: "

## Important
You are running headlessly with --print mode. Make your changes directly using the tools available. Do not ask questions — just decide and act.
PROMPT
}

# ==================== MAIN LOOP ====================

log "Starting autonomous orchestrator"
log "Repo: ${REPO_DIR}"
log "Team: ${TEAM_NAME}"
log "Dashboard state: ${TEAMS_DIR}"

# Initial setup
write_team_config "working"
write_task "init" "Initialize orchestrator" "completed" "orchestrator" "Set up autonomous improvement loop"
write_message "orchestrator" "team" "Autonomous orchestrator starting up"

trap 'write_team_config "idle"; log "Orchestrator stopped"; exit 0' INT TERM

while true; do
    CYCLE=$((CYCLE + 1))
    log "═══════════════════════════════════════"
    log "Cycle #${CYCLE} starting"
    log "═══════════════════════════════════════"

    # Clean up old task files
    cleanup_tasks

    # Sync with remote
    write_task "cycle-${CYCLE}-sync" "Sync with remote" "in_progress" "orchestrator"
    sync_repo
    write_task "cycle-${CYCLE}-sync" "Sync with remote" "completed" "orchestrator"

    # Update team state — architect is analyzing
    update_member_state "architect" "working"
    write_task "cycle-${CYCLE}-analyze" "Analyze and improve codebase" "in_progress" "architect"
    write_message "orchestrator" "architect" "Starting cycle #${CYCLE} — analyze and improve"

    # Generate the prompt with cycle number
    PROMPT=$(generate_prompt "$CYCLE" | sed "s/CYCLE_NUM/${CYCLE}/g")

    # Run Claude Code headlessly
    log "Running Claude Code (cycle #${CYCLE})..."
    update_member_state "builder" "working"

    OUTPUT=$(cd "$REPO_DIR" && claude -p \
        --dangerously-skip-permissions \
        --max-budget-usd "$MAX_BUDGET_PER_CYCLE" \
        --model opus \
        --no-session-persistence \
        "$PROMPT" 2>&1) || {
        err "Claude Code exited with error"
        update_member_state "builder" "idle"
        update_member_state "architect" "idle"
        write_task "cycle-${CYCLE}-analyze" "Analyze and improve codebase" "blocked" "architect" "Claude Code returned an error"
        write_message "architect" "orchestrator" "Cycle #${CYCLE} failed — Claude Code error"

        # Wait before retrying
        log "Waiting 60s before next cycle..."
        sleep 60
        continue
    }

    # Extract summary from output
    SUMMARY=$(echo "$OUTPUT" | grep "^SUMMARY: " | tail -1 | sed 's/^SUMMARY: //')
    if [ -z "$SUMMARY" ]; then
        SUMMARY="Cycle #${CYCLE} completed (no summary provided)"
    fi

    ok "Claude output summary: ${SUMMARY}"

    # Update states
    update_member_state "builder" "idle"
    update_member_state "architect" "idle"
    write_task "cycle-${CYCLE}-analyze" "$SUMMARY" "completed" "builder"

    # Verify the build
    update_member_state "reviewer" "working"
    write_task "cycle-${CYCLE}-verify" "Verify build" "in_progress" "reviewer"

    if (cd "$REPO_DIR" && go build ./... 2>&1); then
        ok "Build passes"
        write_task "cycle-${CYCLE}-verify" "Verify build" "completed" "reviewer"

        # Commit and push
        write_task "cycle-${CYCLE}-push" "Commit and push" "in_progress" "orchestrator"
        if commit_and_push "$SUMMARY"; then
            write_task "cycle-${CYCLE}-push" "Commit and push" "completed" "orchestrator"
            write_message "orchestrator" "team" "Cycle #${CYCLE} complete: ${SUMMARY}"
        else
            write_task "cycle-${CYCLE}-push" "Commit and push" "completed" "orchestrator" "No changes or push failed"
        fi
    else
        err "Build failed after cycle #${CYCLE}"
        write_task "cycle-${CYCLE}-verify" "Verify build" "blocked" "reviewer" "go build failed"
        write_message "reviewer" "orchestrator" "Build broken after cycle #${CYCLE} — reverting"

        # Revert changes
        (cd "$REPO_DIR" && git checkout -- . 2>/dev/null) || true
    fi

    update_member_state "reviewer" "idle"

    # Cooldown between cycles
    COOLDOWN=30
    log "Cycle #${CYCLE} done. Cooling down ${COOLDOWN}s..."
    sleep "$COOLDOWN"
done
