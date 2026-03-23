# session-title-persist

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37449
**Estimated lines:** 100

## Problem

Custom session titles set via /rename are lost when Claude Code exits abnormally because titles are only written to the stat-log index during normal shutdown.

## Solution

A Python CLI tool that scans conversation JSONL files for custom-title records and backfills missing titles into the stat-log index files, making renamed sessions discoverable via claude -r.

## Expected Files

["session_title_persist.py","README.md"]
