# Codex historical cumulative recovery

The [Codex recovery spec](../openspec/specs/token-logger/codex-recovery/spec.md) defines the preview, apply, and committed-history contract.

This document records the accepted core design for explicit repair of eligible
historical Codex cumulative-token histories. Recovery is a separate, reviewed
workflow. Normal ingestion remains fail-closed for histories it cannot
reconcile safely. `Store.Open`, reports, project inspection, and diagnostic
inspection never perform recovery.

## Compatibility model

`usage_events` is immutable recovery evidence: existing event IDs, ingestion
keys, provenance, timestamps, attribution, billing context, and original token
vectors remain as imported. A missing valid provider record is added as an
ordinary usage event using the same identity and ingestion-key rules as normal
Codex import. Correcting an already stored allocation appends a journal row and
advances a current-allocation pointer; it does not update the original event.
The journal is not a request stream and never creates synthetic requests.

The effective-events projection contains each ordinary event exactly once. It
retains the original metadata and selects the latest pointed-to allocation for
the seven token categories: input, output, cache read, cache write,
cache-write-5m, cache-write-1h, and reasoning. All current accounting readers
must use this projection. Raw `usage_events` reads are reserved for immutable
evidence, migration, and writes. With no allocation pointers, the projection
has the same values and report formats as the base table.

The production read-path inventory is explicit:

| Location | Accounting/read purpose | Source used |
| --- | --- | --- |
| `reporting.go` | Normal reports and range summaries | `effective_usage_events` |
| `resources.go` | Project/session metrics and activity extents | `effective_usage_events` |
| `project_inspection.go` | Selected/history/source activity metrics | `effective_usage_events` |
| `storage.go` | Event count and Codex legacy replay comparison | `effective_usage_events` |
| `codex_recovery_preview.go` | Recovery evidence matching; joins immutable identity/provenance with effective vectors | Both, intentionally |
| `migrations.go` | Defines the effective projection from base rows and current allocation heads | `usage_events` plus journal |

Other production reads and writes against `usage_events` are limited to
migration/identity maintenance, ordinary event persistence, and explicit
recovery evidence/conflict checks. Those paths intentionally operate on the
immutable base evidence and do not calculate current accounting totals.

For the accepted reset example, old stored deltas A=100/10 and C=50/5 stay
unchanged. Recovery inserts missing B=50/5 as a normal event and points C to
an effective 100/10 allocation. Accounting then reports 250/25 over three
requests. A repeated apply, import, or restart cannot count a recovery journal
entry as a request or duplicate B.

## Storage and audit

Schema migration 19 adds a private per-database recovery namespace, versioned
run receipts, bounded audit payloads, an append-only allocation journal,
current allocation heads, and source allocation revisions. The namespace is
random, transactionally created, and retained by the verified online backup
mechanism. Source IDs and generations remain private database evidence; safe
previews use opaque local references. Migration 19 is transactional and
immutable, uses the established verified pre-migration backup, and has no
down-migration.

An override journal row carries the prior and replacement seven-category
vectors. A newly inserted ordinary event is separately recorded as an
`inserted` recovery allocation entry; its base event is already the effective
allocation, so it does not need an override head. Run receipts bind a unique
plan digest and permit an idempotent response after a lost apply response.
Audit data is bounded and must contain controlled fields only: it does not
store source bytes, prompts, responses, paths, aliases, raw errors, or
credentials.

## Bounded committed-history inspection

The history API is a read-only projection over committed normalized tables.
It does not deserialize `recovery_runs.audit_json`. A caller can discover a
committed run without retaining a preview token, then inspect its allocation
entries by opaque local run reference:

```go
func (s *Store) ListCodexRecoveries(query CodexRecoveryHistoryQuery) (CodexRecoveryHistoryPage, error)
func (s *Store) InspectCodexRecovery(request CodexRecoveryInspectionRequest) (CodexRecoveryInspection, error)
```

An application first lists recent committed runs, then passes the returned
opaque reference to inspection. This synthetic example does not assume a
particular real database contains a recovery:

```go
func inspectLatestRecovery(store *tokenlogger.Store) (tokenlogger.CodexRecoveryInspection, bool, error) {
	page, err := store.ListCodexRecoveries(tokenlogger.CodexRecoveryHistoryQuery{PageSize: 20})
	if err != nil {
		return tokenlogger.CodexRecoveryInspection{}, false, err
	}
	if len(page.Runs) > 0 {
		return store.InspectCodexRecovery(tokenlogger.CodexRecoveryInspectionRequest{
			RunReference: page.Runs[0].RunReference,
			PageSize:     20,
		})
	}
	return tokenlogger.CodexRecoveryInspection{}, false, nil
}
```

The list query contains `PageSize` and `ContinuationToken`. Its page contains
the contract version, newest-first `Runs`, and `NextToken`. Each
`CodexRecoveryRunSummary` reports an opaque run reference, opaque source
reference, generation, snapshot byte count, committed run format version,
inserted/overridden event counts, and commit time. Parser and algorithm
revisions are retained in the private audit payload but are not copied into
the public projection: the normalized run table does not expose them, and the
history reader intentionally avoids loading the audit payload. Before/after
request totals are also private-audit-only and are not returned; event counts
must not be mistaken for total request counts. Missing public metadata is not
inferred.

The inspection request contains `RunReference`, `PageSize`, and
`ContinuationToken`. Its response contains the same summary, a page of
`CodexRecoveryAllocationDetail` values, `NextToken`, and `EvidenceAsOf` for the
consistent read transaction that produced the page. Allocation details
provide opaque allocation and event references, the closed `override` or
`inserted` kind, an opaque prior-allocation reference when present, and four
separately named values: `Original` is the immutable `usage_events` vector;
`Before` and `After` are the historical vectors recorded by that journal row
(`Before` is unavailable for an insertion); `CurrentEffective` is the current
effective vector at `EvidenceAsOf`. `CurrentAllocationReference` identifies a
current override head when one exists, and `IsCurrentAllocation` says whether
that head is this journal row. An earlier row's `After` is not presented as
the current allocation after a later recovery. An inserted allocation is an
audit entry for an ordinary event, not a request; its `Original` and `After`
vectors agree unless a later override changes its current value.

Each response uses one consistent SQLite read transaction and performs no
writes, provider-file reads, recovery planning, source verification, collector
operation, diagnostic review, or pricing synchronization. Listing follows the
append-only run table's internal row order and captures a high-water row on
the first page. Its authenticated continuation token carries that bound and
the last row, so runs committed after the first page are excluded; start a
fresh list to see them. Allocation rows within a committed run are immutable
and paged by the indexed `(run_id, event_id)` key. Current effective vectors
are evaluated anew in each inspection page's read transaction, so a later
recovery may change `CurrentEffective` between pages; historical `Original`,
`Before`, and `After` remain stable.

The default page size is 20, the hard maximum is 50, allocation detail is
separately paginated at the same 50-entry cap, continuation tokens are limited
to 1 KiB, references are exactly 64 lowercase hexadecimal characters, and
each serialized page is limited to 256 KiB. Invalid page sizes and malformed
or oversized tokens are rejected before history queries.
Continuation tokens are encrypted and authenticated with a domain-separated
key derived from the store's existing recovery namespace and bind the API
version, store, page size, and list snapshot or inspected run. They contain no
plaintext database identifiers. Run references must be exactly 64 lowercase
hexadecimal characters; malformed references and nonexistent runs return the
same fixed not-found error. Corrupt or unavailable persisted evidence returns
a fixed generic error. A response that exceeds its bound fails as a whole;
the API never drops allocation details to fit. Allocation pages use the
existing unique `(run_id, event_id)` index; run listing uses SQLite row order
and does not scan audit blobs. Inspection cross-checks each run's stored
insert/override counts against its allocation rows and verifies that every
allocation still joins to an ordinary event before returning any page;
inconsistent evidence fails the request instead of being silently omitted.

Opaque references, exact local timestamps, token vectors, counts, and
generations are identifying operational metadata, not anonymization. Do not
publish these responses without review. A committed receipt confirms a
transaction committed; it does not prove that the source remains present,
unchanged, healthy, or verified now. `Store.Open` can still migrate the
database and synchronize its catalog before these read-only calls. The history
API is unreleased on this branch; the latest published core release remains
v0.13.1.

## Staged workflow

The core workflow is intentionally split into four reviewable changes:

1. **Storage and effective accounting.** Add the immutable migration and
   effective projection; move all accounting readers to it. No allocation
   writer or recovery API is exposed in this stage.
2. **Bounded preparation and preview.** Explicitly select one existing Codex
   source generation, read and verify its complete snapshot, and reuse the
   existing parser normalization. Prepare is read-only after `Store.Open` and
   returns a bounded, versioned preview with exact changes, safe references,
   and an evidence-bound plan token. `Store.Open` can still apply migrations
   and synchronize the existing catalog, as documented by its API.
3. **Transactional apply.** Require the expected preview token. Under the
   SQLite writer transaction, revalidate the collector, source generation,
   cursor/checkpoint, allocation revision, existing event vectors/identity,
   candidate keys, and exact plan. Commit the receipt, missing ordinary
   events, override journal/head rows, source revision, cursor changes, and
   checkpoint invalidation together. A committed plan returns its original
   receipt on retry. Diagnostics and observer delivery remain best effort and
   cannot undo or retry committed accounting.
4. **Committed history inspection.** Discover committed runs and inspect their
   normalized allocation journal through bounded, store-scoped pages. This
   projection does not make private audit JSON an export format.

Stage 2 exposes `(*Store).PrepareCodexRecovery(ctx, sourcePath)` and a typed
`CodexRecoveryError` with controlled refusal reasons. It uses the existing
Codex parser in a capture-only mode, resolves project/session aliases through
already stored identity mappings, and performs no Store writes. It requires an
existing cursor and source identity. It does not allocate missing identities.
The exact bounded preview currently includes the seven-category before/after
totals, ordinary request counts, changed event references, affected model and
session counts, and the UTC extent of changes. The evidence-bound plan token is
domain separated and keyed by the persistent recovery namespace. The canonical
binding includes every parsed event, its stable identity and provenance, base
and effective vectors, the complete snapshot digest, source identity,
generation, cursor/checkpoint expectations, parser/algorithm revisions, and
allocation revision.

Stage 3 adds `(*Store).ApplyCodexRecovery(ctx, sourcePath, expectedPlanToken)`.
It first returns an existing receipt for an already committed plan, allowing
retries after a lost response without rereading the source. For a new plan it
repeats preparation, verifies the caller's exact token, rereads and verifies
the selected file, then revalidates the evidence inside the SQLite write
transaction. A mismatch is a controlled stale-preview refusal; the operation
does not silently prepare a replacement token.

The writer-transaction file verifier reads no more than the captured snapshot
length plus one sentinel byte, bounded by the 64 MiB recovery cap. It detects
appended or growing input without draining it while holding SQLite's writer
lock; any excess byte makes Apply return `stale_preview` and rolls back before
accounting mutation.

The commit contains the run receipt and bounded audit, inserted ordinary
events, append-only allocation rows and override heads, the incremented
source allocation revision, cursor update, and parser-checkpoint deletion.
Any failure before commit rolls all of these back. The updated cursor records
the verified snapshot but marks it non-reusable, so a normal full import must
verify the post-recovery allocation. The importer captures the source
allocation revision with its cursor/checkpoint expectations and rechecks it
inside its own write transaction. Thus work parsed before Apply cannot commit
after recovery using a stale allocation basis.

The allocation revision is monotonic per stable source identity across
generations. It is a concurrency fence, not an event count. Recovery remains
limited to the bounded snapshot and plan sizes above; the plan and audit are
fully refused if their encoded representation exceeds the cap. A committed
receipt is keyed by the exact evidence-bound token. A rolled-back attempt has
no receipt and can be retried with the same still-current token.

## Eligibility and refusal

Version 1 is limited to one complete, readable, recognized Codex legacy
cumulative source generation. Preparation must match the database evidence
for all existing records, including stable identities, provenance, record
hashes, offsets, attribution, and billing context. It refuses incomplete
tails, a changed generation, conflicting identities, mixed-format or
attribution ambiguity, records that disappear or become zero/no-request
allocations, unsupported changes outside the seven token vectors, and
monetary assertions requiring unsupported reconciliation. It does not
allocate provider identities merely to make recovery possible.

The accepted starting resource limits are 64 MiB for a source snapshot,
100,000 records, 10,000 inserted or overridden events, and 16 MiB of
canonical audit-plan data. Limits must be validated and made explicit in the
preview; an applicable plan is refused rather than silently truncated.
Cancellation must stop planning before mutation.

Preparation checks the opened file size before scanning and enforces the byte
budget in the reader itself, including one sentinel byte to detect growth
after the stat. The record-count pass stops at the first record beyond its
limit. Parsing is bounded to the captured snapshot length plus one sentinel;
growth between passes returns a controlled source-changed refusal. These
limits apply only to explicit recovery, not ordinary ingestion.

The existing monotonic covered-gap and trailing-uncovered Codex recovery paths
remain ordinary ingestion behavior. Reset repair is never invoked implicitly
by import, reporting, inspection, or Store.Open.

## Accounting and pricing

Report fields, JSON/CSV shapes, and numeric formats do not change. Without an
override, output remains identical. After an authorized correction, effective
token totals and request counts can change. Estimated prices are recalculated
from effective tokens using the existing catalog, attribution, and event
timestamps. Recovery does not manufacture provider-reported cost or retain a
stale calculated amount as current. A plan requiring monetary reconciliation
is refused. Compare recovered and fresh imports under the same pricing
evidence.

## Privacy and operational boundaries

Prepare and Apply explicitly read the selected provider source. They do not
change that file. Diagnostic inspection and project inspection remain stored
only and never repair or read provider files. Safe output omits source bytes,
paths, provider IDs, arbitrary parser errors, pricing metadata copied from
callers, prompts, responses, and credentials. Opaque local references,
timestamps, offsets, and exact activity counts can still identify local
activity.

Recovery must not stop or resume a collector automatically. Apply requires an
inactive collector and revalidates that condition under the writer
transaction. An importer parsed before Apply must fail its allocation-revision
check rather than commit stale events after recovery. A successful apply makes
the captured snapshot non-reusable and invalidates the parser checkpoint until
a normal full import verifies the effective allocation. Applying recovery is
not evidence that a diagnostic condition has resolved.
Core versions that predate schema 19 refuse databases upgraded by this
recovery-capable version; operators must use a compatible core binary for
subsequent opens. The migration has no down-migration.

## Compatibility and CLI handoff

The core API owns preview evidence, token validation, transactions, audit,
and effective accounting. The standalone CLI owns commands, rendering,
destination files, export selection/preview/consent, and disclosure policy.
Recovery is not implemented through project inspection or protocol-v1
transport. CLI work may begin only against a published core tag containing
the accepted API. It must not stop/resume collectors automatically and must
surface refusal and stale-preview outcomes without regenerating consent.

## Implementation status

The storage and effective accounting, bounded preparation and preview, and
transactional application stages have merged as PRs #207, #208, and #209.
The preview API is `PrepareCodexRecovery`; the apply API is
`ApplyCodexRecovery`. The bounded committed-history list/inspection API is the
current follow-up and is not yet merged or released. The accepted resource limits and
eligibility rules above are implemented as `CodexRecoveryMaxSnapshotBytes` (64 MiB),
`CodexRecoveryMaxRecords` (100,000), `CodexRecoveryMaxChanges` (10,000), and
`CodexRecoveryMaxPlanBytes` (16 MiB). No applicable preview is truncated; a
bound breach returns a controlled refusal. Parser capture retains at most
100,000 normalized events in memory, in addition to the bounded source stream
reader. Tests using candidate-generated pre-state are reconstructed-state
tests, not evidence of opening a database created by a pre-fix binary; that
distinction matters: the A/B/C version-transition was also exercised with a
temporary database created by the public importer at commit
`acbe54c6c81af456756d14c3235c3d0aaafd1496` (the parent of #203). Its synthetic
source had no optional reasoning field on A/C and had that field on B; the old
binary imported A/C only. Candidate core opened and migrated that database,
previewed one insertion and one override, applied the plan, and read effective
totals of 250/25 over three events. The database and source remained under
`/tmp` and are not committed. This verifies the historical importer-to-current
core transition on this platform; it does not establish that any particular
production database has this cause.

## Acceptance coverage map

| Requirement | Implementation / evidence |
| --- | --- |
| Preserve base event rows; effective accounting uses seven categories | Migration 19 view and accounting reader tests from PR 1; Apply public-API test asserts stable A/C IDs and vectors and 250/25 over three events. |
| Preview is bounded, source-selected, read-only, and evidence-bound | `PrepareCodexRecovery`; `TestPrepareCodexRecoveryPreviewsLegacyCumulativeRepairWithoutWrites`, refusal and privacy tests. |
| Enforce source/record budgets during preparation | `TestPrepareCodexRecoveryRejectsOversizedAndOversizedLineBeforeReading`, `TestPrepareCodexRecoveryStopsAtHardByteBudgetWhenSourceGrows`, and `TestPrepareCodexRecoveryStopsCountingAfterRecordBudget`. |
| Apply only exact reviewed preview and return receipt idempotently | `ApplyCodexRecovery`; A/B/C test repeats the same token after deleting the source and checks the unchanged receipt and event count. |
| Identical concurrent applies across Store handles commit once | `TestConcurrentCodexRecoveryApplyReturnsOneCommittedReceiptAcrossStores`; both callers receive the same committed receipt and the database contains one run, two journal entries, and three ordinary events. |
| Bound source growth during Apply's writer-locked verification | `TestApplyCodexRecoveryBoundsGrowthDuringFinalVerification` asserts only the captured bytes plus one sentinel are read, all accounting state rolls back, and the writer lock is released. |
| Commit all accounting state atomically | `TestApplyCodexRecoveryRollsBackAtEachTransactionalWriteBoundary` injects failures at run, event, journal, head, revision, cursor, and checkpoint writes and verifies the pre-apply state remains. |
| Fence parser work started before Apply | `TestImporterAppendRejectsStaleAllocationRevision` validates the source-revision check in the ordinary append transaction. |
| Reverify the effective allocation through normal import | A/B/C Apply test imports the same full snapshot again, asserts no new event, and checks snapshot reuse is restored only after that import. |
| Open a real historical database transition | Synthetic SQLite database generated by the public importer at the pre-#203 commit above; candidate preview/apply produced the accepted totals. |
| Discover and inspect committed history without the provider source | `TestCodexRecoveryHistoryListsAndInspectsCommittedEvidence`; deletes the source before calls, validates opaque references, exact seven-category original/before/after/current vectors, no serialized private markers, no SQLite changes, and unchanged report JSON. |
| Separate historical allocations from later current heads | `TestCodexRecoveryHistorySeparatesHistoricalAndCurrentAllocations` advances a synthetic later allocation head and confirms the earlier journal `After` remains historical while `CurrentEffective` changes. |
| Bounded history pagination and token scoping | `TestCodexRecoveryHistoryPaginationIsBoundedAndScoped` covers multiple runs, append between pages, allocation pagination, stable reopen references, invalid/tampered/oversized and cross-store/query/run tokens. |
| Large history and bounded response evidence | `TestCodexRecoveryHistoryBoundsLargeRunPages` traverses 121 synthetic committed rows in 50/50/21 pages. `TestCodexRecoveryHistoryDoesNotExposeOrLoadAuditJSON` exercises a 15 MiB private audit blob and checks the indexed allocation plan and row-order run scan. |
| Incomplete committed journal is not silently truncated | `TestCodexRecoveryHistoryRefusesIncompleteAllocationEvidence` removes one synthetic insertion row after disabling its test-only immutability trigger and verifies inspection returns the fixed unavailable error. |
| CLI compatibility | Standalone `komposyn-lg` test suite run against this candidate with an isolated temporary module replacement; no replacement directive is committed. |

The CLI handoff requires the reviewed public APIs in a published core tag and
must retain explicit preview/consent, stale-token handling, and no automatic
collector stop/resume. Local validation includes native Linux unit/race tests
and the standalone CLI suite with a temporary module replacement. Hosted
macOS/Windows checks remain the evidence for native platform behavior; these
checks do not establish the production cause reported in #197.
