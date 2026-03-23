# conversation-path-migrator

**Language:** python
**Source:** https://github.com/anthropics/claude-code/issues/37513
**Estimated lines:** 130

## Problem

Claude Code conversations are tied to absolute directory paths and become inaccessible when a project folder is moved or renamed.

## Solution

A Python CLI tool that takes old and new directory paths, moves the conversation data under ~/.claude/projects/ to the new path key, and rewrites absolute paths inside JSONL files.

## Expected Files

["conversation_migrator.py","README.md"]
