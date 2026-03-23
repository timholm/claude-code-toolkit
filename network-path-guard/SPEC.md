# network-path-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37430
**Estimated lines:** 50

## Problem

Claude Code hangs indefinitely on startup when additionalDirectories in settings.json contains an unreachable network path with no timeout or error message.

## Solution

A SessionStart hook that validates each additionalDirectories path with a 3-second timeout using stat, logging unreachable paths as warnings so users can fix their config.

## Expected Files

["network-path-guard.sh","install.sh","README.md"]
