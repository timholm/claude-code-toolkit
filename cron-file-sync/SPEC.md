# cron-file-sync

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37469
**Estimated lines:** 120

## Problem

Cron jobs created via CronCreate are session-scoped and live only in memory, causing inconsistencies when multiple sessions independently create or delete reminders.

## Solution

A Python daemon that maintains ~/.claude/crons.json as a shared single-source-of-truth file with file locking, syncing cron entries across concurrent sessions via periodic polling.

## Expected Files

["cron_sync.py","install.sh","README.md"]
