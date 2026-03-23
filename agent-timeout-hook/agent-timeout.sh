#!/usr/bin/env bash
# agent-timeout.sh — Background monitor for Claude Code subagents
# Launched via SessionStart hook. Tracks child process lifetimes in a temp
# directory and sends SIGTERM to any that exceed a configurable timeout.
#
# Environment variables:
#   AGENT_TIMEOUT   — max seconds before killing a child process (default: 300)
#   POLL_INTERVAL   — seconds between checks (default: 10)

set -uo pipefail

AGENT_TIMEOUT="${AGENT_TIMEOUT:-300}"
POLL_INTERVAL="${POLL_INTERVAL:-10}"

_monitor() {
    local session_pid="$1"
    local tracking_dir="$2"

    trap 'rm -rf "$tracking_dir"; exit 0' EXIT TERM INT

    while kill -0 "$session_pid" 2>/dev/null; do
        local now
        now=$(date +%s)

        # Discover direct children of the Claude Code session
        local children
        children=$(pgrep -P "$session_pid" 2>/dev/null || true)

        for pid in $children; do
            local tracking_file="$tracking_dir/$pid"
            if [[ ! -f "$tracking_file" ]]; then
                echo "$now" > "$tracking_file"
            else
                local start_time elapsed
                start_time=$(cat "$tracking_file")
                elapsed=$((now - start_time))
                if (( elapsed >= AGENT_TIMEOUT )); then
                    echo "[agent-timeout] PID $pid exceeded ${AGENT_TIMEOUT}s timeout (${elapsed}s elapsed), sending SIGTERM" >&2
                    kill -TERM "$pid" 2>/dev/null || true
                    rm -f "$tracking_file"
                fi
            fi
        done

        # Remove tracking files for processes that already exited
        for f in "$tracking_dir"/[0-9]*; do
            [[ -f "$f" ]] || continue
            local tracked_pid
            tracked_pid=$(basename "$f")
            if ! kill -0 "$tracked_pid" 2>/dev/null; then
                rm -f "$f"
            fi
        done

        sleep "$POLL_INTERVAL"
    done
}

main() {
    # Consume stdin (hook passes session context as JSON)
    cat > /dev/null

    local session_pid=$PPID
    local tracking_dir="${TMPDIR:-/tmp}/agent-timeout-${session_pid}"

    mkdir -p "$tracking_dir"

    # Launch monitor in background, detached from the hook process
    _monitor "$session_pid" "$tracking_dir" &
    disown
}

main
