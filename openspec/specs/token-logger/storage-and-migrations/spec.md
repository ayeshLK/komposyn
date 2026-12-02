# Token Logger Storage and Migrations Specification

## Purpose

Define safe SQLite opening, durable appends, and forward schema upgrades for Token Logger Core.

## Requirements

### Requirement: Safe store opening

Core SHALL inspect an existing database for schema compatibility before configuring writable SQLite state. A compatible Store SHALL enforce foreign keys and use a five-second SQLite busy timeout for ordinary lock contention.

#### Scenario: Open a fresh store

- **WHEN** the path names a new or empty database
- **THEN** Core opens it at the current schema with foreign keys enabled and configures WAL for a file-backed store

#### Scenario: Refuse a newer database

- **WHEN** the existing schema version is newer than Core supports
- **THEN** opening returns a typed unsupported-schema error without changing the database or its WAL sidecars

#### Scenario: Refuse untracked schema

- **WHEN** an existing database has user tables but no KompoSyn migration table, or has other user tables alongside a migration table with no applied version
- **THEN** Core returns an invalid-schema error

#### Scenario: Database has a view and no user tables

- **WHEN** an existing database has a user view but no user tables or KompoSyn migration table
- **THEN** the missing migration table does not cause an invalid-schema refusal during preflight

### Requirement: Forward schema upgrades

Core SHALL upgrade supported numbered schemas through ordered transactional migrations, starting at version 1 and ending at version 19 at this baseline.

#### Scenario: Open an older supported database

- **WHEN** Core opens an existing supported schema that needs migration
- **THEN** the upgrade preserves historical accounting and applies the missing schema and migration records transactionally

#### Scenario: Determine the current schema version

- **WHEN** an existing database has KompoSyn migration records
- **THEN** Core uses the maximum recorded migration version for preflight and determines forward upgrades from that version

#### Scenario: Upgrade from schema 18

- **WHEN** Core migrates a schema 18 database to schema 19
- **THEN** it adds Codex recovery history and effective accounting while preserving original usage events and their provenance

### Requirement: Verified pre-migration backup

Core SHALL create and verify a consistent SQLite online backup before migrating an existing database. The backup SHALL include source and target schema versions, creation time, and Core version.

#### Scenario: Backup created

- **WHEN** an existing compatible database needs migration
- **THEN** Core verifies the backup's integrity, schema and metadata before applying DDL and exposes its path to the caller

#### Scenario: No backup needed

- **WHEN** a Store opens a new, in-memory, or already-current database
- **THEN** the migration backup path is empty

#### Scenario: Destination unavailable

- **WHEN** the requested backup destination already exists or backup creation or verification fails
- **THEN** opening fails before migration and leaves the original usable

#### Scenario: Migration fails after backup

- **WHEN** a migration fails after Core verifies the backup
- **THEN** the upgrade transaction rolls back and both the database and backup remain usable

### Requirement: Atomic accounting writes

Core SHALL commit events and their accompanying reference, reconciliation, cursor, and checkpoint updates together.

#### Scenario: Batch persistence fails

- **WHEN** a write fails after part of an append has been prepared
- **THEN** neither the related records nor the cursor or checkpoint advance become durable

#### Scenario: Duplicate stable key

- **WHEN** an append includes an ingestion key already present
- **THEN** Core accounts for the duplicate without inserting a second event

### Requirement: Standalone consumer compatibility

Core SHALL preserve supported Go API and event-format behavior relied on by the independent komposyn-lg client.

#### Scenario: Candidate changes affect compatibility

- **WHEN** a candidate changes a Core API or storage contract used by komposyn-lg
- **THEN** candidate CI exercises the public standalone suite in isolation with a temporary module replacement

#### Scenario: Consumer examines versions

- **WHEN** a caller inspects supported event versions and database schema compatibility
- **THEN** Core advertises event-format versions 1 through 4 independently of the SQLite migration range
