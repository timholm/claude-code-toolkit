#!/usr/bin/env bash
#
# supervisor.sh -- Launches the WorkCenter supervisor agent in a persistent loop.
#
# The supervisor runs `claude --print` with the supervisor CLAUDE.md instructions,
# polling external triggers and spawning work via the WorkCenter API.
#
# Usage:
#   ./supervisor.sh                     # Run with defaults
#   CYCLE_INTERVAL=60 ./supervisor.sh   # Custom poll interval
#   CLAUDE_DIR=/custom/.claude ./supervisor.sh
#
set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLAUDE_MD="${SUPERVISOR_CLAUDE_MD:-${SCRIPT_DIR}/CLAUDE.md}"
CLAUDE_DIR="${CLAUDE_DIR:-${HOME}/.claude}"
WORKCENTER_API="${WORKCENTER_API:-http://localhost:8080}"
CYCLE_INTERVAL="${CYCLE_INTERVAL:-30}"
MAX_FAILURES=5
LOG_PREFIX="[supervisor]"

# Ensure claude is available
if ! command -v claude &>/dev/null; then
    echo "${LOG_PREFIX} ERROR: 'claude' not found in PATH" >&2
    exit 1
fi

# Ensure CLAUDE.md exists
if [[ ! -f "${CLAUDE_MD}" ]]; then
    echo "${LOG_PREFIX} ERROR: CLAUDE.md not found at ${CLAUDE_MD}" >&2
    exit 1
fi

# Ensure state directories exist
mkdir -p "${CLAUDE_DIR}/teams" "${CLAUDE_DIR}/tasks"

# Wait for WorkCenter API to be ready
wait_for_api() {
    local retries=0
    local max_retries=30
    echo "${LOG_PREFIX} Waiting for WorkCenter API at ${WORKCENTER_API}..."
    while ! curl -sf "${WORKCENTER_API}/health" >/dev/null 2>&1; do
        retries=$((retries + 1))
        if [[ ${retries} -ge ${max_retries} ]]; then
            echo "${LOG_PREFIX} ERROR: WorkCenter API not ready after ${max_retries} attempts" >&2
            return 1
        fi
        sleep 2
    done
    echo "${LOG_PREFIX} WorkCenter API is ready"
}

# Build the supervisor prompt for each cycle
build_prompt() {
    local cycle_num=$1
    cat <<PROMPT
You are the WorkCenter supervisor (cycle #${cycle_num}).

Current time: $(date -u +"%Y-%m-%dT%H:%M:%SZ")
WorkCenter API: ${WORKCENTER_API}

Execute your decision loop:
1. Check Slack for new requests (use slack tools if available)
2. Check Gmail for actionable emails (use gmail tools if available)
3. Check Calendar for upcoming scheduled tasks (use gcal tools if available)
4. For each new objective found, call POST ${WORKCENTER_API}/api/decompose
5. Check running teams: GET ${WORKCENTER_API}/api/teams
6. Report completed work back to the source channel
7. Handle any errors or stuck agents

If no new work is found and all agents are idle, report "No pending work" and exit.

Important: Only process NEW items you haven't seen before. Check timestamps carefully.
PROMPT
}

# Main supervisor loop
main() {
    echo "${LOG_PREFIX} Starting supervisor agent"
    echo "${LOG_PREFIX}   CLAUDE.md: ${CLAUDE_MD}"
    echo "${LOG_PREFIX}   API: ${WORKCENTER_API}"
    echo "${LOG_PREFIX}   Cycle interval: ${CYCLE_INTERVAL}s"
    echo "${LOG_PREFIX}   Claude dir: ${CLAUDE_DIR}"

    wait_for_api || exit 1

    local consecutive_failures=0
    local cycle=0

    while true; do
        cycle=$((cycle + 1))
        echo ""
        echo "${LOG_PREFIX} === Cycle #${cycle} starting at $(date -u +"%H:%M:%S") ==="

        local prompt
        prompt="$(build_prompt ${cycle})"

        # Run claude with the supervisor instructions
        if claude \
            --print \
            --output-format stream-json \
            --system-prompt "$(cat "${CLAUDE_MD}")" \
            -p "${prompt}" \
            2>>"${CLAUDE_DIR}/supervisor-stderr.log"; then

            consecutive_failures=0
            echo "${LOG_PREFIX} Cycle #${cycle} completed successfully"
        else
            consecutive_failures=$((consecutive_failures + 1))
            echo "${LOG_PREFIX} WARNING: Cycle #${cycle} failed (${consecutive_failures}/${MAX_FAILURES})" >&2

            if [[ ${consecutive_failures} -ge ${MAX_FAILURES} ]]; then
                echo "${LOG_PREFIX} ERROR: ${MAX_FAILURES} consecutive failures, exiting" >&2
                exit 1
            fi
        fi

        echo "${LOG_PREFIX} Sleeping ${CYCLE_INTERVAL}s until next cycle..."
        sleep "${CYCLE_INTERVAL}"
    done
}

# Handle signals gracefully
trap 'echo "${LOG_PREFIX} Received SIGTERM, shutting down..."; exit 0' SIGTERM
trap 'echo "${LOG_PREFIX} Received SIGINT, shutting down..."; exit 0' SIGINT

main "$@"
