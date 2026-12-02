# Token Logger Ingestion

## MODIFIED Requirements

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
