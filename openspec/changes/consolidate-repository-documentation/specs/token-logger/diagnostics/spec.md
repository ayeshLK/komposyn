# Token Logger Diagnostics

## MODIFIED Requirements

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
