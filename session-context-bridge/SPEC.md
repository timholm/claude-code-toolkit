# session-context-bridge

**Language:** python
**Source:** https://www.reddit.com/r/ChatGPTPro/comments/1rz2sjq/context_silos_caused_by_using_different_ais_for/
**Estimated lines:** 110

## Problem

Developers using multiple AI tools (Claude Code, Codex, Gemini) lose all context when switching between them, requiring re-explanation of project state in every new tool.

## Solution

A Python CLI that exports the current Claude Code session state (recent decisions, file changes, open tasks) to a portable SESSION_LOG.md file formatted for easy import into other AI coding tools.

## Expected Files

["session_bridge.py","README.md"]
