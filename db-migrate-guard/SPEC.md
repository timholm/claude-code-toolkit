# db-migrate-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37439
**Estimated lines:** 70

## Problem

Claude Code can run destructive database migration commands like migrate:fresh that silently wipe production data when environment files are missing.

## Solution

A PreToolUse hook that intercepts Bash tool calls containing destructive database commands (migrate:fresh, db:wipe, DROP TABLE, truncate) and blocks execution unless the corresponding environment file exists.

## Expected Files

["db-migrate-guard.sh","install.sh","README.md"]
