# parentuuid-chain-repair

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37437
**Estimated lines:** 115

## Problem

API 403 retry mechanism corrupts parentUuid chains by pointing retry messages to subagent progress entries, causing entire conversation history to be lost on session resume.

## Solution

A Python CLI that scans conversation JSONL files, detects user messages whose parentUuid points to progress or subagent messages instead of the main conversation chain, and rewrites them to the correct parent.

## Expected Files

["parentuuid_repair.py","README.md"]
