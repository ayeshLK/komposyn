# Proposal

## Why

Approved file editing has shipped in source across several pull requests. A single behavioral baseline gives future harness changes a set of reviewable requirements for preserving the approval boundary and handling stale files.

## What Changes

- Record behavior from source revision `22aee36247b7eaa905fcc82c9af3e2c315f9a138`, including the original edit implementation and the retained read ID fix.
- Specify when editing is available, what makes an approved read eligible for editing, what an edit approval authorizes, and what the user can expect if the target changes or the write is interrupted.

## Capabilities

### New Capabilities

- `approved-file-editing` covers the experimental chat's approval and execution contract for editing one existing file.

### Modified Capabilities

## Impact

This is an OpenSpec baseline for existing source behavior in the experimental `komposyn` chat. The implementation and retained read ID fix are documented in [PR #367](https://github.com/ayeshLK/komposyn/pull/367) and [PR #371](https://github.com/ayeshLK/komposyn/pull/371).
