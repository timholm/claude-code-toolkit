# work-checkpoint-hook

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37464
**Estimated lines:** 80

## Problem

Context compression causes complete memory loss of recent tool calls, making Claude forget completed file operations and attempt to redo entire batches of work.

## Solution

A PostToolUse hook that appends a one-line summary of each completed Write and Edit tool call to a .claude/checkpoint.md file, creating a durable record that survives context compression.

## Expected Files

["work_checkpoint.py","install.sh","README.md"]
