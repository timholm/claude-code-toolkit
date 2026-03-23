# plan-accept-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37475
**Estimated lines:** 55

## Problem

Claude Code auto-accepts pending plans when a session is re-initialized after idle time, executing plans the user intended to review or modify with their feedback.

## Solution

A PreToolUse hook that detects ExitPlanMode calls within 10 seconds of session re-initialization and returns an ask decision, forcing explicit user confirmation before plan execution.

## Expected Files

["plan-accept-guard.sh","install.sh","README.md"]
