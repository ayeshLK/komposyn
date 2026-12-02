# Proposal

## Why

The approved file editing spec gives reviewers a baseline for one part of the experimental chat. Capture the other shipped contracts so future changes can state exactly what they preserve or change across the Go module.

## What Changes

- Record supported behavior at merged `master` revision `76debf157cb277edb6737d14edd4fa42f6c24277` as OpenSpec requirements and scenarios.
- Use the public Go API, terminal workflows, and release artifacts as the observable surfaces. Use source, tests, and maintainer documentation to verify normal, refused, and recovery paths.
- Reuse the [approved file editing spec](https://github.com/ayeshLK/komposyn/blob/76debf157cb277edb6737d14edd4fa42f6c24277/openspec/specs/approved-file-editing/spec.md) for its existing requirements.

## Capabilities

### New Capabilities

- `token-logger/events-and-identity` covers event validation, provenance, and resource identity and inspection.
- `token-logger/storage-and-migrations` covers SQLite opening, atomic writes, schema upgrades, and verified backups.
- `token-logger/ingestion` covers source discovery, provider normalization, snapshots, cursors, and idempotence.
- `token-logger/collector` covers immediate and persistent polling, registered sources, leases, and health.
- `token-logger/pricing-and-reports` covers price evidence, estimates, aggregation, and output semantics.
- `token-logger/diagnostics` covers sanitized failures, bounded observation, local evidence, and review.
- `token-logger/codex-recovery` covers explicit preview, exact apply, and committed history inspection.
- `experimental-chat/conversation` covers terminal text chat, data lifecycle, and working directory behavior.
- `experimental-chat/provider-auth-and-models` covers authentication routes, profiles, model discovery, and provider contracts.
- `experimental-chat/conversation-tools` covers client-tool dispatch, authorization, temporary plans, and structured user input.
- `experimental-chat/filesystem-disclosure` covers approved file reads, directory listings, and literal search.
- `experimental-chat/approved-file-creation` covers the bounded creation form of `apply_patch`.
- `komposyn-distribution` covers module and executable versioning, signed artifacts, installers, and release verification.

### Modified Capabilities

## Impact

The baseline documents current source behavior for Token Logger Core and the experimental `komposyn` executable. It records Core's compatibility obligations to the separately maintained `komposyn-lg` CLI. Platform and provider conditions in the specs describe the supported source paths at the reference revision.
