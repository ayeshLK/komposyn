# Token Logger Events and Identity Specification

## Purpose

Define the normalized usage facts and stable resource identities exposed by Token Logger Core.

## Requirements

### Requirement: Validated usage events

Core SHALL validate normalized usage events before persistence and preserve source provenance independently of billing and resource identity.

#### Scenario: Invalid input

- **WHEN** an event has invalid required identity, event-format, token, timestamp, or cost data
- **THEN** the append returns an error without persisting the invalid event

#### Scenario: Imported provenance

- **WHEN** an adapter emits an accepted record
- **THEN** the event retains its adapter, source identity, source record identity, and available offset and record hash

#### Scenario: Exact accounting values

- **WHEN** usage and cost are persisted
- **THEN** token counts and monetary microunits remain integers and cost carries its currency when supplied

#### Scenario: Cost amount without currency

- **WHEN** an otherwise valid event carries a cost amount without a currency
- **THEN** Core accepts and preserves the amount without assigning a currency

### Requirement: Stable project and session identity

Core SHALL reconcile provider-scoped aliases to KompoSyn-owned project and session IDs and keep established identities stable across imports.

#### Scenario: Known alias

- **WHEN** an import encounters an established alias in the relevant provider scope
- **THEN** it reuses the mapped identity

#### Scenario: Unique location match

- **WHEN** a project has no established alias and its canonical location identifies one known project
- **THEN** the import can associate the new alias with that project

#### Scenario: Ambiguous identity

- **WHEN** location or alias evidence conflicts, or two projects merely share a name
- **THEN** Core preserves the existing identities, never merges by display name, and records path-free warnings for detected reconciliation conflicts

#### Scenario: Better name evidence

- **WHEN** reliable metadata supersedes a known provisional project name
- **THEN** Core can promote the name and its origin while preserving the project ID and its references

### Requirement: Resource queries include unattributed usage

Core SHALL expose project and session resource summaries over stored usage, including synthetic Unattributed buckets for missing references.

#### Scenario: Unattributed usage

- **WHEN** accepted events lack project or session references
- **THEN** resource summaries include their usage under reserved synthetic identities and reconcile with unfiltered usage

#### Scenario: Reserved identity supplied to persistence

- **WHEN** a caller attempts to persist a project or session using a synthetic navigation ID
- **THEN** Core refuses the write

### Requirement: Bounded project inspection

Core SHALL provide read-only, versioned inspection of stored project evidence for a valid half-open UTC range, with separately bounded pages and a privacy-reduced projection.

#### Scenario: Inspect a stored project

- **WHEN** a caller inspects an existing project with a valid time range and page
- **THEN** the response distinguishes selected activity from stored historical activity and supplies bounded location, alias, warning, and source evidence

#### Scenario: Inspect missing project or partial history

- **WHEN** the project is absent or has no matching events in the selected range
- **THEN** inspection distinguishes existence from matching activity and does not infer provider-history completeness

#### Scenario: Inspect privacy-sensitive evidence

- **WHEN** persisted references include paths, raw identifiers, or free-form text
- **THEN** inspection returns controlled labels and stable digests where supported while keeping source files untouched

#### Scenario: Inspect invalid page

- **WHEN** a request exceeds the supported page bounds of 50 items or 100,000 offset, or has an invalid time range
- **THEN** inspection rejects the request

#### Scenario: Interpret advisory recovery classification

- **WHEN** inspection classifies stored project evidence for possible recovery
- **THEN** it distinguishes missing evidence, reconciliation warnings, metadata-only sessions, activity outside the selected range, candidate fallback names, unavailable legacy name provenance, and cases where no repair is indicated
- **AND** a candidate name classification recommends separate review without changing names, while missing or insufficient evidence does not recommend deletion, reconstruction, or inferred fallback decisions

#### Scenario: Exact source has a supported cursor fingerprint

- **WHEN** the complete stored event source ID matches a cursor source ID and the stored fingerprint is a 64-character lowercase hexadecimal SHA-256 value
- **THEN** inspection marks cursor evidence available and returns a digest of the fingerprint with its byte offset, source generation, pending-tail state, and snapshot reusability

#### Scenario: Exact cursor evidence is unavailable

- **WHEN** there is no exact source ID match or the matching cursor has a missing or unsupported fingerprint
- **THEN** inspection marks cursor evidence unavailable and omits the fingerprint digest, byte offset, source generation, pending-tail state, and snapshot reusability
