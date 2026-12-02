# Architecture

## Component-first direction

KompoSyn develops independently useful components and evaluates how they compose.
The [vision](vision.md) describes the open product direction.

## Implemented today

Token Logger Core normalizes supported provider usage records into SQLite and
exposes Go APIs for collection, reports, and diagnostics. The experimental
`komposyn` executable composes a terminal UI, temporary chat runtime, and
bundled model-provider adapters. The [capability matrix](harness/capability-availability.md)
describes source, binary, provider route, and host availability.

```mermaid
flowchart LR
  A[Codex and Claude local usage files] --> B[Provider adapter]
  B --> C[Normalized usage events]
  C --> D[SQLite store]
  D --> E[Reports and diagnostics]
  F[Standalone komposyn-lg CLI] --> G[Core Go API]
  G --> B
  G --> D
```

## Component boundaries

- `plugins/token-logger/` owns domain behavior, adapters, persistence, pricing,
  reports, and diagnostics. See the [Core API](core-api.md) and
  [Token Logger specs](../openspec/specs/token-logger/).
- `cmd/harness/` composes the experimental chat. The host resolves one
  credential per provider operation and owns tool authorization and execution.
  Provider adapters own their wire requests and native continuation. The UI
  renders host state and submits user decisions through its role-specific
  contract. See the [chat specs](../openspec/specs/experimental-chat/) and
  [harness guide](harness/README.md).
- [`komposyn-lg`](https://github.com/ayeshLK/komposyn-lg) owns production command
  dispatch, settings, consent, data-directory selection, process lifecycle,
  and protocol-v1 transport. It consumes a tagged Core module.

## Relationship to the future harness

The temporary chat tests the provider and UI boundaries within the shipped
terminal workflow. The [vision](vision.md) describes the open plugin lifecycle
and distribution questions.

## Import and collection flow

The import and collector paths classify, verify, and parse one authoritative
source observation. Bounded streaming keeps fingerprints and record offsets
tied to the verified observation. The [ingestion spec](../openspec/specs/token-logger/ingestion/spec.md)
defines source changes, normalized accounting, stable keys, and pending tails.
The [collector spec](../openspec/specs/token-logger/collector/spec.md) defines
polling, registered roots, lease ownership, and health.

## Source replacement safety

An unchanged reusable source can skip parsing. A verified append can continue
from its compatible checkpoint without reparsing committed history. The
collector uses verified full replay when a checkpoint is unavailable, invalid,
or cannot preserve accounting and attribution. Source verification still
checks the full observation. See the [collector performance baseline](collector-performance-baseline.md)
for benchmark commands and measured profiles.

## Persistence boundary

The [storage spec](../openspec/specs/token-logger/storage-and-migrations/spec.md)
defines safe opening, verified pre-migration backups, and atomic accounting
writes. The [data model](data-model.md) describes persistence structures.
Use the [backup guide](migration-backups.md) for recovery procedures.

## Reporting semantics

The [pricing and reports spec](../openspec/specs/token-logger/pricing-and-reports/spec.md)
defines estimate provenance, exact output, and local civil-time grouping.
The [pricing guide](pricing-catalog.md) covers catalog maintenance.
