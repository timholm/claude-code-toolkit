# dotfile-write-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37478
**Estimated lines:** 65

## Problem

Claude Code repeatedly destroys critical user environment files like .bashrc and .aws/ without confirmation despite explicit instructions in CLAUDE.md to always confirm writes.

## Solution

A PreToolUse hook that intercepts Edit, Write, and Bash tool calls targeting a configurable list of protected dotfile paths and forces an ask confirmation regardless of permission mode.

## Expected Files

["dotfile-guard.sh","protected-paths.txt","install.sh","README.md"]
