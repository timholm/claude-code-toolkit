# failure-memory-bank

**Language:** python
**Source:** http://arxiv.org/abs/2603.17826v1
**Estimated lines:** 210

## Problem

Code repair agents repeat the same failed repair strategies because they don't learn from past failures within a session.

## Solution

Build a persistent failure memory bank that captures failed repair attempts, extracts failure patterns (what was tried, why it failed, what to avoid), and injects relevant anti-patterns as context into subsequent repair attempts. Integrates as middleware for any coding agent.

## Expected Files

["failure_bank.py","pattern_extractor.py","README.md","test_bank.py"]
