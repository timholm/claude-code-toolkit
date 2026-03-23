# keychain-backup-hook

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37512
**Estimated lines:** 65

## Problem

Setting CLAUDE_CODE_OAUTH_TOKEN as an environment variable causes Claude Code to silently delete the macOS Keychain credential entry on exit, breaking all other sessions.

## Solution

A SessionStart hook that detects CLAUDE_CODE_OAUTH_TOKEN and backs up the Keychain credential entry to a secure temp file, paired with a SessionEnd hook that restores it if deleted.

## Expected Files

["keychain-backup.sh","keychain-restore.sh","install.sh","README.md"]
