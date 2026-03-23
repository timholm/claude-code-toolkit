# agent-timeout-hook

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37521
**Estimated lines:** 75

## Problem

Subagents freeze indefinitely during execution with no timeout, no error, and no recovery path, requiring manual Ctrl+C to recover the entire session.

## Solution

A bash background monitor launched via SessionStart hook that tracks agent process start times in a temp directory and sends SIGTERM to any agent exceeding a configurable timeout.

## Expected Files

["agent-timeout.sh","install.sh","README.md"]
