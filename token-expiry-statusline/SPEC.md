# token-expiry-statusline

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37468
**Estimated lines:** 50

## Problem

OAuth session tokens expire silently during active work, killing all running agents mid-execution with no prior warning.

## Solution

A statusLine command that reads the OAuth token expiration timestamp from the macOS Keychain or credential file and displays a countdown timer, turning red when less than 10 minutes remain.

## Expected Files

["token-expiry-status.sh","install.sh","README.md"]
