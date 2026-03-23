# nested-config-guard

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37517
**Estimated lines:** 30

## Problem

Claude Code creates a nested ~/.claude/.claude/ directory when started from its own global config folder, saving project-local settings to the wrong location.

## Solution

A SessionStart hook that checks if the current working directory is inside ~/.claude/ and prints a prominent warning suggesting the user change to a project directory instead.

## Expected Files

["nested-config-guard.sh","install.sh","README.md"]
