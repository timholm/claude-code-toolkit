# mcp-orphan-killer

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37482
**Estimated lines:** 55

## Problem

MCP stdio servers silently lose their stdin pipe after 10-20 minutes and become orphaned processes with PPID=1 that accumulate across sessions.

## Solution

A bash CLI tool that finds MCP server processes orphaned to PID 1 by matching known server patterns, displays them with age and memory usage, and kills them after confirmation.

## Expected Files

["mcp-orphan-killer.sh","README.md"]
