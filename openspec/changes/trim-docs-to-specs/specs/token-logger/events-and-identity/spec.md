# Token Logger Events and Identity

## MODIFIED Requirements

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
