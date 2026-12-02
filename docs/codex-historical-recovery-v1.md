# Codex historical recovery

The [Codex recovery spec](../openspec/specs/token-logger/codex-recovery/spec.md)
defines the supported recovery and committed-history behavior. This guide
provides the library entry points and release-specific implementation
evidence. Recovery is an explicit repair workflow; normal ingestion,
`Store.Open`, reports, project inspection, and diagnostic inspection do not
perform it.

## Library workflow

Open a `Store`, then prepare a preview for one selected existing Codex source:

```go
preview, err := store.PrepareCodexRecovery(ctx, sourcePath)
```

Review the returned totals and changes, then apply only the preview token:

```go
receipt, err := store.ApplyCodexRecovery(ctx, sourcePath, preview.PlanToken)
```

Preparation and a new apply require an inactive collector. Apply revalidates
the selected source and stored evidence and refuses a stale preview; it does
not prepare a replacement plan. A committed token can be retried to retrieve
its original receipt. The source file is read for this explicit operation but
is never modified. Preparation does not write the Store. `Store.Open` may
perform migrations and catalog synchronization before the recovery methods are
called.

Recovery accepts only complete, readable, recognized legacy cumulative
histories whose existing records match stored identity and provenance. It
refuses ambiguous histories, unsupported allocation changes, monetary
reconciliation, and work beyond the limits: 64 MiB, 100,000 records, 10,000
changed events, and 16 MiB of encoded plan data. Original usage events remain
available as evidence; accounting reads the effective allocation projection.
See the spec for refusal cases, transaction boundaries, and privacy details.

Committed runs can be discovered and inspected without the provider source:

```go
func inspectFirstRecovery(store *tokenlogger.Store) error {
    page, err := store.ListCodexRecoveries(tokenlogger.CodexRecoveryHistoryQuery{PageSize: 20})
    if err != nil {
        return err
    }
    if len(page.Runs) == 0 {
        return nil
    }
    details, err := store.InspectCodexRecovery(tokenlogger.CodexRecoveryInspectionRequest{
        RunReference: page.Runs[0].RunReference,
        PageSize:     20,
    })
    if err != nil {
        return err
    }
    _ = details
    return nil
}
```

Import `tokenlogger` from
`github.com/ayeshLK/komposyn/plugins/token-logger` for this example. The
first run-list page captures a high-water row; later commits do not enter that
pagination walk. Allocation entries within a run are immutable, but each
inspection page reads current effective vectors in its own transaction.
Therefore `CurrentEffective` may change between pages after a later recovery,
while `Original`, `Before`, and `After` remain historical and stable.

History responses are bounded, paginated, and use opaque local references.
They include identifying operational metadata and require review before
sharing. Use `go doc -all` for the precise exported types in the version being
consumed.

## Implementation and compatibility evidence

Preview, apply, and effective accounting merged in PRs #207, #208, and #209.
Committed-history listing and inspection are included in core v0.14.0. Schema
19 has no down-migration. The standalone CLI owns command rendering, export
selection, consent, and disclosure policy; its integration requires a
published core release containing these APIs. Recovery is not part of
protocol-v1 transport.

A synthetic A/B/C transition was tested from a database created by the public
importer at pre-fix commit
[`acbe54c`](https://github.com/ayeshLK/komposyn/commit/acbe54c6c81af456756d14c3235c3d0aaafd1496).
The candidate core previewed and applied one insertion and one override, then
reported 250/25 over three events. The temporary database and source were not
committed. This demonstrates that tested version transition on that platform;
it does not identify the cause of any production database's history.
