# Token Logger Diagnostics

## MODIFIED Requirements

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
