# permission-mode-restore

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37420
**Estimated lines:** 60

## Problem

Bypass permission mode is permanently lost for the rest of a session after a PreToolUse hook returns an ask decision and the user approves the action.

## Solution

A paired PreToolUse/PostToolUse hook set that saves the current permission mode to a marker file before hook-triggered ask dialogs and auto-allows subsequent tool calls when bypass mode was previously active.

## Expected Files

["permission-guard-pre.sh","permission-guard-post.sh","install.sh","README.md"]
