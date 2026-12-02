# Experimental Chat Approved File Creation Specification

## Purpose

Define the approved single-file creation form of apply_patch for the experimental terminal chat.

## Requirements

### Requirement: Profile-gated creation

The chat SHALL expose creation only on a supported client-tool route with Linux amd64, trusted Bubblewrap descriptor binding, and a retained local ext4 startup mutation scope.

#### Scenario: Host or route unavailable

- **WHEN** the inspected backend, startup scope, or provider route fails the supported profile
- **THEN** creation is unavailable

#### Scenario: Working directory changes

- **WHEN** the user changes the working directory or resets the conversation
- **THEN** creation continues to use the original retained startup scope

#### Scenario: Live authority changes

- **WHEN** required owner coverage, scope identity, policy, service, or cleanup state is no longer current
- **THEN** the host refuses creation or withholds a stale result according to the operation's stage

### Requirement: Bounded creation request

The creation form of apply_patch SHALL accept a canonical relative path below the startup mutation scope and explicit NUL-free UTF-8 content of up to 64 KiB.

#### Scenario: Empty text is valid

- **WHEN** the request supplies an eligible path and an explicit empty content string
- **THEN** the host can prepare a zero-byte file for approval

#### Scenario: Invalid request

- **WHEN** the path is absolute, contains traversal or unsupported components, or the body exceeds its bounds or mixes edit and creation fields
- **THEN** the runtime rejects the request before an effect

#### Scenario: Parent unavailable or ineligible

- **WHEN** the destination has no existing eligible in-scope parent
- **THEN** the host refuses creation and creates no directories

### Requirement: Exact once approval and no-replace publication

The host SHALL show the exact target, complete proposed contents or diff, and provider destination. It SHALL require once approval and create one regular file without replacing existing entries.

#### Scenario: Approved new destination

- **WHEN** the authorization is current and the eligible destination remains absent at publication
- **THEN** the host creates one file with the approved bytes

#### Scenario: Existing destination or collision

- **WHEN** a filesystem entry already occupies the destination during preparation or publication
- **THEN** the host refuses creation and leaves the existing entry in place

#### Scenario: Approval refused or stale

- **WHEN** the user denies, cancels, redirects, or the approval no longer matches the live proposal
- **THEN** the host does not create the file under that approval

### Requirement: Single-attempt creation outcomes

The host SHALL report a typed creation outcome and preserve one-shot semantics when publication or cleanup cannot be confirmed.

#### Scenario: Publication is uncertain

- **WHEN** the host cannot confirm whether the file was created
- **THEN** the runtime stops further tool continuation for the unknown outcome and never automatically replays the attempt or deletes a possible committed file

#### Scenario: Cleanup is unconfirmed

- **WHEN** required worker or resource cleanup cannot be confirmed
- **THEN** the service retains cleanup ownership and blocks affected admissions

#### Scenario: Provider continuation fails after creation

- **WHEN** the provider fails after the host confirmed creation
- **THEN** the completed effect remains recorded and is not repeated
