# multiline-statusline

**Language:** bash
**Source:** https://github.com/anthropics/claude-code/issues/37522
**Estimated lines:** 35

## Problem

Multi-line statusLine output is concatenated into a single string and truncated to one terminal width, causing row 2+ to be cut off or lost entirely.

## Solution

A bash wrapper script for statusLine commands that splits output on newlines and truncates each line independently to the terminal width using tput cols, preserving all rows.

## Expected Files

["multiline-status.sh","README.md"]
