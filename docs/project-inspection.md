# Project inspection evidence

The [events and identity spec](../openspec/specs/token-logger/events-and-identity/spec.md) defines the supported project inspection boundary.

Store.InspectProject is a bounded, read-only library query for persisted
evidence associated with one KompoSyn project ID. It returns a versioned
ProjectInspection response; it does not change the existing JSON/CSV report
formats or the standalone CLI protocol-v1 messages.

## Calling the API

The request requires a project ID and a non-empty UTC half-open time range:

```go
inspection, err := store.InspectProject(tokenlogger.ProjectInspectionRequest{
    ProjectID: projectID,
    From:      from.UTC(),
    To:        to.UTC(),
    Limit:     20,
    Offset:    0,
})
```

From is inclusive and To is exclusive. Limit defaults to 20 and is restricted
to 1–50. Offset is restricted to 0–100,000. Locations, aliases, warnings, and
source evidence each carry their own total and has_more page metadata, with
deterministic ordering. Each call reads one SQLite transaction snapshot.
Separate page calls do not share a snapshot token, so a concurrent import
between calls can change the offsets represented by later pages.

The response format is version 2. Consumers of version 1 must update for the
renamed identity fields and inspection-specific selected-usage type. The
response is bounded, but SQLite work is not a fixed-cost operation:
selected/history aggregates scale with the project's stored events, and
evidence total counts scale with persisted references. Each returned page is
limited to at most 50 items. Offset has a hard ceiling; if a page reports
truncated=true, additional records exist beyond the accessible page range.
Raw project IDs and display names are not returned; the response carries stable
SHA-256 digests and sets `text_omitted` when a name was present. These digests
remain identifying and should be treated as sensitive. `selected_usage` uses
an inspection-specific type: exact numeric measures and costs are preserved,
currency/provider/basis labels are allowlisted, arbitrary cost reasons are
aggregated under `other`, and pricing version, selector, effective-date text,
notes, source, and source URL are omitted. A present custom source is reported
as `pricing_source: "recorded"`. Existing report JSON/CSV continues to expose
its established values and is not sanitized by this projection.

Cursor fingerprints are returned as a digest only when the stored cursor value
is a lowercase 64-character SHA-256 hex digest. Missing or malformed values
produce `cursor_status: "unavailable"` and omit cursor details; arbitrary
caller-supplied text is never represented as verified fingerprint evidence.
Exact event counts, time bounds, stable digests, and page totals can still be
identifying. This API is privacy-reduced, not anonymous or automatically safe
to publish. Returned errors are outside the serialized inspection projection
and require separate review before sharing.

The query itself performs only SQL reads. It does not open provider files,
start or stop collection, refresh report ranges, call the network, write
diagnostics, or mutate project/session identities. It returns hashes instead
of raw project IDs, names, filesystem locations, aliases, scopes, or source IDs. Warning kinds,
messages, adapters, and provenance labels are allowlisted before returning.

This does not make opening the database read-only. Store.Open retains its
existing safe-open behavior: it can create the database, apply required
numbered migrations after making and verifying a pre-migration backup, and
synchronize the embedded pricing catalog. Call InspectProject on an already
opened Store when the caller needs the query's no-write guarantee.

## Response interpretation

The result distinguishes selected-range activity from stored historical
activity. It includes separately paged source, alias, location, and warning
evidence. Page calls are independent snapshots, so concurrent imports may
affect later offsets. The response is privacy-reduced and still identifying.
Review it before sharing.

`recovery_classification` is advisory and never performs a repair:

- `not_found`: no stored project or Unattributed evidence matches; this does
  not recommend deletion or reconstruction.
- `review_reconciliation_evidence`: persisted warnings need review; identities
  are not merged or reassigned.
- `retain_metadata_only_session`: stored sessions have no persisted usage;
  retain them as metadata-only or unobserved rather than treating zero usage as
  invalid.
- `inactive_in_selected_range`: usage exists outside the selected range or
  filters; this is not a claim about lifetime completeness.
- `candidate_name_review`: a fallback label and recorded location support a
  separate name review, but no name is changed.
- `insufficient_evidence_leave_unchanged`: legacy label origin is unavailable;
  do not infer a fallback decision from the display name or adapter label.
- `no_repair_indicated`: stored evidence does not establish a repair need.

Open the Store before using inspection. Store opening may create a database,
apply migrations with verified backups, and synchronize the pricing catalog.
The inspection query itself reads stored data and does not open provider files
or change collection state.

For schema 19 effective accounting, see the
[Codex recovery guide](codex-historical-recovery-v1.md). The
[events and identity spec](../openspec/specs/token-logger/events-and-identity/spec.md)
owns the inspection contract.
