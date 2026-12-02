# Architecture

KompoSyn contains Token Logger Core and an experimental temporary-chat
executable. The [vision](vision.md) describes project direction. The
[OpenSpec capabilities](../openspec/specs/) define implemented behavior.

```mermaid
flowchart LR
  A[Codex and Claude local usage files] --> B[Provider adapter]
  B --> C[Normalized usage events]
  C --> D[SQLite store]
  D --> E[Reports and diagnostics]
  F[Standalone komposyn-lg CLI] --> G[Core Go API]
  G --> B
  G --> D
  H[Terminal UI] <--> I[Temporary chat runtime]
  I <--> J[Provider adapters]
```

## Ownership

- plugins/token-logger/ owns the reusable Go API, provider adapters,
  persistence, pricing, reports, and diagnostics. See the
  [Token Logger specs](../openspec/specs/token-logger/), [Core API](core-api.md),
  and [schema reference](data-model.md).
- cmd/harness/ composes the experimental chat. The host resolves credentials
  and authorizes tools. Providers own their request and continuation formats.
  See the [experimental-chat specs](../openspec/specs/experimental-chat/) and
  [harness guide](harness/README.md).
- [komposyn-lg](https://github.com/ayeshLK/komposyn-lg) owns production
  command dispatch, settings, consent, data-directory selection, process
  lifecycle, and protocol-v1 transport. It consumes a tagged Core module.

## Operating procedures

See [migration and recovery](migrations.md), [backup recovery](migration-backups.md),
and [collector measurements](collector-performance-baseline.md).
