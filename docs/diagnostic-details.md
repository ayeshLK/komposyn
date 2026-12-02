# Persisted diagnostic details

The [diagnostics spec](../openspec/specs/token-logger/diagnostics/spec.md)
defines persisted evidence, condition, and review behavior. The
[diagnostics API guide](diagnostics-contract-v1.md) covers transient observer
integration.

After opening a `Store`, use `Store.ListDiagnosticDetails` and
`Store.InspectDiagnosticDetail` to page and inspect stored findings. These
calls read local evidence; they do not inspect provider files, repair data, or
acquire a collector lease. `Store.ReviewDiagnosticDetail` is different: it
commits a compare-and-set update to persisted review state using the evidence
revision returned by inspection. It does not change legacy diagnostic review
state or authorize export. `Store.Open` may create or migrate the database and
synchronize its catalog before these calls.

The API returns controlled fields, opaque database-scoped references,
timestamps, offsets, generations, and exact counters. It omits raw messages,
paths, provider IDs, filenames, and source content. Exact activity metadata can
still identify local activity, so review responses before sharing them.

Pages default to 20 items and cap at 100. A database retains at most 4,096
detailed problems and four location samples per problem. Counters use decimal
strings to preserve the `uint64` range and expose saturation or truncation.
Review state is separate from operational condition; updates use the evidence
revision returned by inspection and can fail with
`ErrDiagnosticReviewConflict` if material evidence changed.

Migration 18 adds the detail model. Backup and migration behavior is described
in [migration backups](migration-backups.md). Tracker selection, rendering,
export consent, and disclosure routing belong to the standalone CLI.
