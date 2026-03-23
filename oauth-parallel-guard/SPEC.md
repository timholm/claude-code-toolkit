# oauth-parallel-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37520
**Estimated lines:** 55

## Problem

Multiple parallel agents cause 401 authentication errors because OAuth tokens are not properly validated or refreshed before concurrent agent spawns.

## Solution

A PreToolUse hook for Agent tool calls that checks OAuth token validity by reading the credential expiry timestamp, returning deny with a login reminder if the token has expired or expires within 5 minutes.

## Expected Files

["oauth-parallel-guard.sh","install.sh","README.md"]
