# bg-task-respawn-limiter

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37490
**Estimated lines:** 80

## Problem

Background bash tasks in Claude Code can respawn infinitely when commands hang, creating fork bombs that consume all system resources.

## Solution

A bash wrapper installed as a Claude Code hook that tracks background task PIDs in a temp file and enforces a configurable maximum respawn count per command pattern, killing runaway processes and logging incidents.

## Expected Files

["bg-task-limiter.sh","install.sh","README.md"]
