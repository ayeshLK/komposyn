# Token Logger Pricing and Reports Specification

## Purpose

Define cost selection, usage aggregation, and stable machine-readable and human-readable reports over stored events.

## Requirements

### Requirement: Offline pricing rules and provenance

Core SHALL synchronize the embedded pricing catalog locally and idempotently, preserve custom rules, and associate rules with exact rates, currency, effective intervals, and provenance.

#### Scenario: Repeated store open

- **WHEN** the same catalog is synchronized again
- **THEN** existing bundled entries and custom rules remain usable without duplicate catalog entries or network access

#### Scenario: Indeterminate pricing rule

- **WHEN** recorded evidence cannot uniquely select compatible pricing rates
- **THEN** Core reports unknown cost with a reason rather than inferring unsupported context

#### Scenario: Historical event

- **WHEN** a stored event predates a catalog update
- **THEN** pricing uses its recorded billing evidence and effective date without rewriting the event

### Requirement: Cost calculation and provenance

Core SHALL use exact rates and round the final estimate once per event to integer microunits. Reports SHALL keep provider-reported costs and catalog estimates distinct.

#### Scenario: Reported cost fallback

- **WHEN** an event has a stored cost with status `reported` and no dedicated provider cost amount
- **THEN** the query uses that stored amount as the provider-reported cost and calculates the estimate independently

#### Scenario: Stored calculated cost

- **WHEN** an event has a stored cost with status `calculated` but the catalog cannot estimate the event
- **THEN** the report leaves the estimate unknown

#### Scenario: Usage with subset counts

- **WHEN** an event reports a total and a subset such as cached or reasoning tokens
- **THEN** estimation handles the supported chargeable categories without charging the same tokens twice

#### Scenario: Billing context unavailable

- **WHEN** a model's rate depends on missing service tier, region, speed, or cache-write duration evidence
- **THEN** the estimate remains unknown and reports the coverage reason

#### Scenario: Mixed pricing coverage

- **WHEN** some matching events can be priced and others cannot
- **THEN** aggregate output retains known amounts and identifies incomplete pricing coverage

#### Scenario: Currency conflict or overflow

- **WHEN** amounts cannot be combined exactly in one currency and within supported integer bounds
- **THEN** Core preserves currency uncertainty or returns an aggregation error as applicable

### Requirement: Usage report selection

Core SHALL apply the caller's filters and requested grouping to stored effective usage and expose the requested dimensions and totals.

#### Scenario: Filter and group events

- **WHEN** the caller supplies a nonempty half-open UTC range and requests hourly, daily, weekly, monthly, project, session, client, provider, or model grouping
- **THEN** the query aggregates matching usage with stable group and total semantics

#### Scenario: Recovered allocations

- **WHEN** an accepted recovery allocation is effective for a selected event
- **THEN** reports use effective usage without changing base event provenance or output shape

#### Scenario: Duplicate groups

- **WHEN** the caller repeats a grouping dimension
- **THEN** the query rejects the request

### Requirement: Local civil time

Core SHALL group hourly reports by local civil hour using the selected IANA reporting time zone, defaulting to UTC.

#### Scenario: Daylight-saving fold

- **WHEN** two matching events occur in repeated local hours with different offsets
- **THEN** they remain distinct hourly buckets with their offsets preserved

#### Scenario: Fractional UTC offset

- **WHEN** the reporting zone has a fractional offset
- **THEN** the bucket starts on the local civil hour and preserves that offset

### Requirement: Exact report serialization

Core SHALL preserve exact numeric values in JSON and CSV and provide human-safe table formatting independently.

#### Scenario: Write a machine-readable report

- **WHEN** a caller serializes the report as JSON or CSV
- **THEN** the output keeps its established shape and exact accounting values

#### Scenario: Write a terminal report

- **WHEN** a caller renders untrusted dimension labels or uses a narrow terminal width
- **THEN** human rendering escapes unsafe control text and adapts layout while preserving the represented data
