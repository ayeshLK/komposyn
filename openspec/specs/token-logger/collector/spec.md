# Token Logger Collector Specification

## Purpose

Define how Core polls configured usage sources and coordinates persistent collection within one data store.

## Requirements

### Requirement: Polling lifecycle

Core SHALL provide one-off and recurring collection with explicit root configuration, typed poll outcomes, and cancellation at safe boundaries.

#### Scenario: Immediate collection

- **WHEN** the caller starts RunImmediate
- **THEN** the collector performs an initial poll and then polls at the configured interval until stopped

#### Scenario: Root or source fails

- **WHEN** a configured root or source has a recoverable discovery or import failure
- **THEN** the poll records the failure and continues with independent sources it can process

#### Scenario: Cancellation

- **WHEN** the caller cancels a poll during discovery or parsing
- **THEN** the collector stops at a safe boundary and coupled writes commit atomically or leave the prior state intact

### Requirement: Persistent source registry

Core SHALL store persistent roots with stable identities, enabled state, and administrative health. Foreground or embedded collection SHALL use its supplied roots without mutating this registry.

#### Scenario: Register equivalent roots

- **WHEN** a caller registers equivalent paths including symlink aliases that resolve to the same root
- **THEN** the registry associates them with the same canonical source registration

#### Scenario: Disable a persistent root

- **WHEN** a caller removes a registered root
- **THEN** the root is disabled and excluded from enabled-only listings

#### Scenario: Run with explicit roots

- **WHEN** foreground or embedded collection uses a caller-supplied root list
- **THEN** the operation does not register or disable those roots

### Requirement: Singleton persistent collector

Core SHALL coordinate one active collector lease per data store with an instance ID, heartbeat, stale detection, and cooperative stop.

#### Scenario: Lease already healthy

- **WHEN** a second instance tries to acquire a lease held by a healthy owner
- **THEN** the second instance does not become the owner

#### Scenario: Lease stale

- **WHEN** an instance acquires after the previous lease becomes stale
- **THEN** Core can install a new owner and preserves run history

#### Scenario: Stop requested

- **WHEN** a stop request is recorded while the current owner is polling
- **THEN** the stop state remains visible across poll updates until the owner cooperatively exits

### Requirement: Collection health and history

Core SHALL keep current lifecycle, latest poll result, cumulative typed outcomes, and completed runs available independently. Persisted health text SHALL be sanitized.

#### Scenario: Poll has warnings

- **WHEN** a running collector reports an incomplete source or another recoverable problem
- **THEN** poll health reflects the problem while lifecycle still reports the running instance

#### Scenario: Run ends

- **WHEN** the owner releases its lease
- **THEN** Core records the terminal run state and retains the run in history
