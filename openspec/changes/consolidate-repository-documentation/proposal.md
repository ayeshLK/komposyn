# Proposal

## Why

The merged OpenSpec baseline now covers the main implemented capabilities, while the repository guides mix current contracts, operating instructions, and older research. Consolidate those sources so readers can find accurate guidance and reviewers can trace requirements to their evidence.

## What Changes

- Reconcile the documentation at `531d9bc636e29d45beabb3d5eccde3bd5dbfb646` against the current source, tests, and main specs. Record a disposition for every tracked file under `docs/`.
- Group the existing approved file editing spec under `experimental-chat/` and update its guide links.
- Put verified behavioral guarantees in the relevant OpenSpec capability. Use the root README, contributor guide, agent instructions, and security policy as navigation and policy entry points, with focused operational guides for longer procedures.
- Consolidate repeated guidance and correct stale claims about schema 19, verified append continuation, and shipped source capabilities. Preserve historical decisions, scoped acceptance, and artifact verification at stable references.
- Reconcile links, anchors, references from automation and runner instructions, and documentation entry points before retiring redundant copies.

## Capabilities

### New Capabilities

### Modified Capabilities

- `experimental-chat/provider-auth-and-models` specifies the credential file protections, serialized updates, and the authorization URL boundary.

- `experimental-chat/conversation` records the destination boundary for approved tool results.
- `token-logger/ingestion` makes the provider-content storage boundary explicit.
- `token-logger/diagnostics` records bounded collector summary evidence and transient source references.

## Impact

The change affects repository documentation, navigation, and the behavioral specifications for credential storage, chat disclosure, ingestion, and diagnostics. The underlying auth handling and other runtime behavior are already implemented.
