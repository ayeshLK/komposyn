# Token Logger Diagnostics Specification

## Purpose

Expose sanitized local operational evidence with separate failure, observation, and review lifecycles.

## Requirements

### Requirement: Sanitized diagnostic records

Core SHALL sanitize and deduplicate legacy operational diagnostic messages, normalize category values, and retain supplied version metadata under the legacy recording rules. Structured diagnostic details have separate size and field bounds.

#### Scenario: Same failure recurs

- **WHEN** a matching sanitized failure is recorded again
- **THEN** Core updates occurrence state on the existing fingerprint

#### Scenario: Diagnostic evidence is read

- **WHEN** a caller asks for pending diagnostics or a diagnostic report
- **THEN** Core returns local destination-neutral evidence without opening a public report or sending data

#### Scenario: Legacy category and version metadata

- **WHEN** a caller records a new legacy diagnostic with an unrecognized category and supplied version values
- **THEN** the category is stored as unknown and the version values are stored as supplied

#### Scenario: Security-sensitive recurrence

- **WHEN** a repeated diagnostic gains a security-sensitive classification
- **THEN** Core preserves the security classification on later recurrence

### Requirement: Typed safe failure projection

Core SHALL expose controlled structured failure data while preserving the ordinary Go error chain for callers.

#### Scenario: Schema refusal during observed open

- **WHEN** observed store opening refuses an unsupported database schema
- **THEN** the operation returns its typed error and the caller can receive the safe diagnostic observation

#### Scenario: Unsafe or unavailable details

- **WHEN** the raw error contains arbitrary text or the structured fields are unavailable
- **THEN** the safe projection omits raw text and exposes controlled reasons and availability

### Requirement: Bounded caller-owned observation

Core SHALL offer a transient nonblocking mailbox with caller-controlled capacity and enqueue or drop statistics.

#### Scenario: Default and supported capacity

- **WHEN** a caller creates an observer with zero or an explicit capacity from 1 through 256
- **THEN** Core creates a mailbox with capacity 64 for zero or the requested capacity otherwise

#### Scenario: Queue full

- **WHEN** the mailbox is full when Core tries to enqueue
- **THEN** Core records a drop without blocking or failing the observed operation

#### Scenario: Drain observation

- **WHEN** a consumer reads available events
- **THEN** the mailbox provides transient observations without creating durable evidence or closing on behalf of the caller

#### Scenario: Observed poll or run encounters many conditions

- **WHEN** an observed collector poll or run encounters more than 256 distinct condition keys in its scope
- **THEN** its summaries retain at most 256 condition keys and mark truncation
- **AND** omitted keys do not change the underlying collection result

#### Scenario: Source failure has a known transient reference

- **WHEN** Core observes a source failure with an available Store-scoped source reference
- **THEN** the observer receives an opaque reference scoped to that Store handle
- **AND** the reference does not identify the raw source path or provider record

### Requirement: Bounded persisted diagnostic evidence

Core SHALL expose bounded local problem summaries and details using database-scoped opaque references, controlled fields, and exact observation counters.

#### Scenario: Repeated or out-of-order findings

- **WHEN** trusted accounting records distinct findings or replays a recently retained finding ID
- **THEN** distinct findings count even when committed out of order and recently retained replays do not increment counts

#### Scenario: Capacity exceeded

- **WHEN** the logical model reaches 4,096 detailed problems per database, 64 recent finding IDs per problem, or four retained location samples per problem
- **THEN** Core exposes the applicable availability, saturation, or truncation signal

#### Scenario: Page persisted details

- **WHEN** the caller lists detailed problems
- **THEN** Core returns bounded keyset pages with a default size of 20 and a maximum page size of 100
- **AND** separate page requests do not share a frozen snapshot

#### Scenario: Evidence cannot persist

- **WHEN** a detail write fails after an import committed
- **THEN** the import stays committed and the detail model reports loss of availability within its supported scope

#### Scenario: Invalid continuation token

- **WHEN** a list request supplies a malformed continuation token, one longer than 1 KiB, or one issued for different query settings
- **THEN** Core rejects the query

#### Scenario: Encode persisted diagnostic evidence

- **WHEN** Core returns persisted diagnostic evidence
- **THEN** each serialized diagnostic detail is at most 8 KiB and a serialized list response is at most 1 MiB

### Requirement: Operational condition and review

Core SHALL track operational condition independently of review state and require current material evidence for a review update.

#### Scenario: Relevant complete absence

- **WHEN** a newer complete evaluation covers the same subject and condition and finds no issue
- **THEN** Core can resolve the condition without erasing historical counts

#### Scenario: Incomplete evaluation

- **WHEN** a newer applicable evaluation is incomplete, cancelled, or insufficient to establish absence
- **THEN** it cannot establish resolution and may leave the condition unknown

#### Scenario: Stale review

- **WHEN** a caller reviews a problem using a superseded material evidence revision
- **THEN** Core returns a review conflict without changing review state
