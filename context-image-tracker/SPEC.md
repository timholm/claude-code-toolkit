# context-image-tracker

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37461
**Estimated lines:** 45

## Problem

Images accumulate silently in conversation context and trigger dimension limit errors at low context usage, but users have no visibility into how many images are loaded.

## Solution

A statusLine command that counts image content blocks in the current session JSONL file by grepping for image type entries and displays the total count and estimated size.

## Expected Files

["context-image-tracker.sh","install.sh","README.md"]
