# jsonl-content-fixer

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37452
**Estimated lines:** 95

## Problem

Voice-dictated messages stored as plain strings instead of content arrays in JSONL conversation files cause context compaction to break message alternation and corrupt conversations permanently.

## Solution

A Python CLI tool that scans conversation JSONL files, identifies user messages with string-type content, rewrites them to the correct array-of-objects format, and backs up originals.

## Expected Files

["jsonl_fixer.py","README.md"]
