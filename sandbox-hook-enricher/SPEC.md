# sandbox-hook-enricher

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37450
**Estimated lines:** 50

## Problem

PreToolUse hooks have no way to know whether sandbox is enabled, forcing hook authors to fragily parse settings.json directly to respect the user's trust boundaries.

## Solution

A bash wrapper script that reads sandbox.enabled and autoAllowBashIfSandboxed from settings.json and injects them as environment variables before delegating to the actual hook script.

## Expected Files

["sandbox-enricher.sh","install.sh","README.md"]
