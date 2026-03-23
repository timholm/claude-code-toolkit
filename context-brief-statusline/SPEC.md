# context-brief-statusline

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37519
**Estimated lines:** 40

## Problem

The /context command output is too verbose for quick checks, showing full inventory listings when users just want to see how much context runway they have left.

## Solution

A statusLine command that reads the context bridge file at /tmp/claude-ctx-{session_id}.json and displays a compact one-line bar showing used percentage and remaining tokens with color coding.

## Expected Files

["context-brief.sh","install.sh","README.md"]
