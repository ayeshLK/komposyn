# Token Logger Ingestion Specification

## Purpose

Normalize supported provider-owned usage records into durable accounting while preserving source identity and import progress.

## Requirements

### Requirement: Read-only verified source observations

Core SHALL treat provider sources as read-only and use one authoritative verified observation for provider classification, fingerprints, parsing, and offsets.

#### Scenario: Source changes during import

- **WHEN** a file changes or is replaced during observation or verification
- **THEN** Core discards the inconsistent candidate and retries within bounded limits without committing stale data

#### Scenario: No supported provider evidence

- **WHEN** a source lacks positive Codex or Claude classification evidence
- **THEN** Core declines provider import and records no inferred usage

#### Scenario: Aliases of a source

- **WHEN** explicit import and polling encounter different spellings of the same canonical source
- **THEN** Core preserves the established source identity and stable keys

#### Scenario: Provider record contains source content

- **WHEN** Core imports usage from a provider record that also contains prompts, responses, or provider credentials
- **THEN** it persists normalized usage and supported provenance without intentionally storing the raw record, prompts, responses, or credentials

### Requirement: Strict provider normalization

Core SHALL normalize supported Codex and Claude usage records with provider-specific usage-shape checks and typed outcomes.

#### Scenario: Cumulative Codex usage

- **WHEN** an accepted Codex record advances a valid cumulative baseline
- **THEN** Core accounts for the new usage without double-counting mirrored snapshots or duplicate response records

#### Scenario: Claude message usage

- **WHEN** a supported Claude message contains valid usage and attribution
- **THEN** Core emits normalized usage and retains observed model, cache, and billing evidence when supported

#### Scenario: Unsupported or invalid usage

- **WHEN** a record uses ambiguous aliases, unsupported usage fields, invalid counts, or conflicting cumulative evidence
- **THEN** Core applies the relevant typed outcome without crediting unsupported usage

#### Scenario: Non-usage provider records

- **WHEN** a positively classified source contains metadata or informational records with no usage
- **THEN** Core can retain supported attribution context without emitting a usage event

### Requirement: Committed cursors and source generations

Core SHALL use stable ingestion keys and an atomic cursor advance to support safe repeated import, appends, and source replacement.

#### Scenario: Exact reusable snapshot

- **WHEN** the complete digest matches a committed reusable snapshot
- **THEN** Core can skip parsing previously accounted history while preserving pending-tail visibility

#### Scenario: Verified append

- **WHEN** a source grows and its previously observed prefix remains valid
- **THEN** Core retains the source generation and only adds previously unaccounted events

#### Scenario: Source replacement

- **WHEN** the committed source prefix no longer matches
- **THEN** Core uses a new generation so reused offsets do not collide with prior source records

#### Scenario: Incomplete final record

- **WHEN** an incomplete terminal record becomes readable after later bytes arrive
- **THEN** Core retries it without modifying the provider file or duplicating accepted events

### Requirement: Verified continuation and replay

Core SHALL resume from a parser checkpoint only when the checkpoint and source evidence support continuation with the same accounting as replay.

#### Scenario: Reusable checkpoint

- **WHEN** a compatible checkpoint and verified source prefix establish the complete-record boundary
- **THEN** Core can continue without reparsing committed history

#### Scenario: Checkpoint cannot establish equivalent accounting

- **WHEN** the checkpoint is absent, corrupt, incompatible, or new records require reattribution of earlier records
- **THEN** Core uses verified full replay and retains idempotent accounting

#### Scenario: Concurrent cursor change

- **WHEN** a concurrent import supersedes the cursor or checkpoint used to prepare the result
- **THEN** Core discards the candidate and retries within bounded limits or returns an error
