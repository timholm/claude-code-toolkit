# session-title-backfill

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37474
**Estimated lines:** 85

## Problem

CLI-launched sessions frequently lack ai-title records and do not appear in the /resume picker, making them impossible to find and resume by name.

## Solution

A Python CLI that scans all conversation JSONL files missing ai-title records, extracts the first user message as a title candidate, and appends a synthetic ai-title record.

## Expected Files

["title_backfill.py","README.md"]
