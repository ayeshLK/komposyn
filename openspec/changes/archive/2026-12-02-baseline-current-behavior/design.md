# Design

## Context

See the [proposal](proposal.md) for the baseline revision and capability inventory. The repository ships the Token Logger Go library and the experimental terminal chat. Core also has a compatibility boundary with the independently released `komposyn-lg` CLI.

## Goals

- Give each observable contract a stable spec path so a future delta can name the behavior it changes.
- Give reviewers a way to trace requirements to source and tests at the reference revision.

## Decisions

### Use capability boundaries

Organize the baseline by caller-visible behavior. For example, an import can preserve its provider normalization contract while changing how it persists an atomic append. Distinct ingestion and storage specs let that change touch the relevant requirements. Keep the established approved file editing capability at its current spec path. Filesystem disclosure owns publication of approved data, while the editing spec owns the handoff from an eligible read receipt to an edit proposal.

### Keep normative behavior at the supported surface

Write scenarios around public Go API calls, terminal interactions, provider-facing results, and signed distribution outcomes. Include file and provider restrictions where they determine whether an operation is available. Reuse the existing repository documentation for operator procedures, implementation rationale, and dated acceptance evidence.

### Use a pinned revision for cross-checks

The checkout used to produce the baseline has the same Git tree as the merged reference revision. When a guide describes an earlier implementation stage, verify the contract in the source and tests at that revision. For example, `plugins/token-logger/schema.go` and its tests establish schema 19 even though `docs/migrations.md` still lists version 18.

## Evidence by surface

| Surface | Repository evidence |
|---|---|
| Events, identity, storage, and migrations | `docs/core-api.md`, `docs/data-model.md`, `docs/project-inspection.md`, `docs/migration-backups.md`, and the identity, inspection, schema, and storage tests in `plugins/token-logger/` |
| Ingestion and collection | The Codex, Claude, streaming-source, checkpoint, collector, and watch-runtime tests in `plugins/token-logger/` |
| Pricing, reports, diagnostics, and recovery | `docs/pricing-catalog.md`, the diagnostics contract and detail guides, `docs/codex-historical-recovery-v1.md`, and the corresponding Core tests |
| Chat, provider routes, and tools | `docs/harness/README.md`, `docs/harness/capability-availability.md`, the runtime and sandbox tests in `internal/harness/`, and the provider, tool, and terminal UI tests in `plugins/` |
| Signed release and installation | `docs/release-verification.md`, `docs/installation.md`, and the two release workflows in `.github/workflows/` |

## Risks and trade-offs

- Source support, signed binary availability, and native acceptance can differ. Keep source behavior pinned to the reference revision and use the recorded release or acceptance evidence for claims about specific artifacts and platforms.
- Shared contracts such as atomic cursor updates and authority checks span capabilities. Update the spec that owns each guarantee when a later change alters it, and review dependent scenarios as part of that change.
