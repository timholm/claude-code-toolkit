# thinking-block-repair

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37485
**Estimated lines:** 90

## Problem

Extended thinking sessions crash with API 400 errors when conversation history replay strips reasoning_content from prior assistant messages containing tool calls.

## Solution

A Python CLI that scans conversation JSONL files for assistant messages with tool calls missing reasoning_content blocks, inserting minimal placeholder thinking entries to restore API compatibility.

## Expected Files

["thinking_repair.py","README.md"]
