# Proposal

## Why

After the documentation consolidation, readers still encounter behavioral rules in both OpenSpec and the guides, and historical records account for more than half of the tracked documentation paths. Make the capability specs authoritative for implemented behavior and reduce the documentation tree while keeping procedures and evidence usable.

## What Changes

- Start from the reviewed consolidation in PR #376. Complete its spec sync and archive before applying this follow-up.
- Check remaining behavioral claims against the owning capability, source, and tests. Capture verified contract details in OpenSpec and retire repeated prose.
- Keep the root guides and a focused set of installation, recovery, API usage, contributor, and release procedures. Shorten the architecture guide and chat capability matrix.
- Replace eligible historical copies with commit-pinned references. Preserve active runner inputs, release evidence, ADR conventions, and published paths and anchors with known consumers.

## Capabilities

### New Capabilities

### Modified Capabilities

- `token-logger/events-and-identity` records the exact-source and validated-fingerprint boundary for project inspection cursor evidence.
- `token-logger/diagnostics` records the byte limits for the public persisted diagnostic detail and pagination APIs.

## Impact

This changes the documentation tree, root guide links, and OpenSpec requirements for behavior already implemented by Token Logger. It requires no runtime, database, API, installer, or release workflow changes.
