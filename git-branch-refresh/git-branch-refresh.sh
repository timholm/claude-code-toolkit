#!/usr/bin/env bash
# git-branch-refresh.sh — SessionStart hook for Claude Code
# Updates the status line with the current git branch so it stays
# accurate across --resume sessions and branch switches.

set -euo pipefail

# Determine the current git branch. Prefer git branch --show-current
# (Git 2.22+), fall back to rev-parse for older versions, and finally
# handle detached-HEAD by showing the short SHA.
get_branch() {
  local branch
  branch="$(git branch --show-current 2>/dev/null)" && [ -n "$branch" ] && {
    printf '%s' "$branch"
    return
  }

  branch="$(git rev-parse --abbrev-ref HEAD 2>/dev/null)" && [ -n "$branch" ] && [ "$branch" != "HEAD" ] && {
    printf '%s' "$branch"
    return
  }

  # Detached HEAD — show short commit hash
  local sha
  sha="$(git rev-parse --short HEAD 2>/dev/null)" && [ -n "$sha" ] && {
    printf '%s' "($sha)"
    return
  }

  # Not a git repo or git not available
  return 1
}

branch="$(get_branch)" || exit 0

# Emit the hook response that sets the Claude Code status line.
printf '{"iconName":"git-branch","text":"%s"}\n' "$branch"
