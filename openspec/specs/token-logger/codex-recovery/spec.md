# Token Logger Codex Recovery Specification

## Purpose

Define explicit recovery of eligible historical Codex cumulative accounting and bounded inspection of committed corrections.

## Requirements

### Requirement: Explicit bounded recovery preview

Core SHALL prepare recovery for one selected, recognized legacy cumulative Codex source generation using existing attribution and verified source evidence. Preparation SHALL require an inactive collector and keep the opened Store and source file unchanged.

#### Scenario: Eligible recovery

- **WHEN** a caller previews a complete eligible source with an existing cursor and unambiguous matching evidence
- **THEN** Core returns controlled before-and-after totals, affected references and counts, and an evidence-bound opaque plan token

#### Scenario: Unsupported or oversized source

- **WHEN** the snapshot is incomplete, ambiguous, unsupported, or exceeds the recovery bounds
- **THEN** Core returns a typed refusal without truncating an applicable plan or allocating new provider identities

#### Scenario: Collector active during preview

- **WHEN** preparation finds an active collector
- **THEN** Core returns a typed collector-active refusal without producing a plan or altering collection

#### Scenario: Recovery limits

- **WHEN** a snapshot exceeds 64 MiB, 100,000 records, 10,000 inserted or overridden events, or 16 MiB of encoded plan data
- **THEN** Core refuses recovery without applying a correction

### Requirement: Apply only the reviewed plan

Core SHALL apply only the exact requested plan after revalidating source and stored evidence under its write transaction. Recovery SHALL require an inactive collector for a new commit.

#### Scenario: Apply preparation returns a refusal

- **WHEN** preparation during apply detects a changed generation or an incomplete snapshot
- **THEN** Core returns the applicable preparation refusal without committing a replacement plan

#### Scenario: Preview token or transaction evidence no longer matches

- **WHEN** preparation produces a different plan token or the transaction recheck detects changed source or stored evidence
- **THEN** Core returns a stale-preview refusal without committing a replacement plan

#### Scenario: Collector active

- **WHEN** the collector is active during apply
- **THEN** Core refuses a new commit without stopping or restarting collection

#### Scenario: Commit or rollback

- **WHEN** a valid plan applies or a persistence step fails
- **THEN** journal, accounting, cursor and checkpoint changes, and the receipt commit together or roll back together

#### Scenario: Already committed request

- **WHEN** the caller retries an already committed plan token
- **THEN** Core returns the original receipt without rereading the source

### Requirement: Effective accounting preserves base evidence

Core SHALL keep original events and provenance available while projecting accepted correction allocations into effective usage.

#### Scenario: Matching report after correction

- **WHEN** a report includes corrected events
- **THEN** effective tokens and requests reflect the allocation and estimates are recalculated from stored pricing evidence

#### Scenario: Correction requires monetary reconciliation

- **WHEN** the plan would require unsupported changes to monetary assertions
- **THEN** Core refuses the plan

#### Scenario: An import was prepared before apply

- **WHEN** the import attempts to commit using an earlier allocation revision
- **THEN** Core refuses the stale accounting candidate

### Requirement: Bounded committed recovery history

Core SHALL provide read-only, versioned listing and inspection of committed recovery runs using opaque local references and bounded pages.

#### Scenario: Inspect a committed run

- **WHEN** a caller uses an opaque run reference from the list
- **THEN** Core returns normalized allocation evidence without reading provider files or exposing private audit JSON

#### Scenario: Browse activity

- **WHEN** a caller lists runs or pages through one run's evidence
- **THEN** Core supplies stable page ordering and reports page continuation within the supported scope
