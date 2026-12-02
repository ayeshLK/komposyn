# Experimental Chat Filesystem Disclosure Specification

## Purpose

Define the bounded host-authorized read, list, and search results that the temporary chat can disclose to a selected provider.

## Requirements

### Requirement: Conditional read-only tools

KompoSyn SHALL advertise filesystem disclosure only on a supported client-tool route with the inspected trusted Linux backend and operation-specific host enforcement.

#### Scenario: Prerequisite missing

- **WHEN** the host backend is unavailable, untrusted, or lacks a required operation profile
- **THEN** the affected tool is unavailable and the runtime grants no weaker fallback

#### Scenario: Working directory changes

- **WHEN** the user selects a valid working directory
- **THEN** it supplies context for relative paths and grants no disclosure authority

### Requirement: Exact target and destination approval

The host SHALL require separate explicit once approval for each filesystem disclosure, binding it to the exact resolved target, effective options where applicable, and provider destination.

#### Scenario: Review a call

- **WHEN** the runtime requests filesystem approval
- **THEN** the user sees the target, provider destination, and the applicable read or directory disclosure scope before approving

#### Scenario: Context or authority becomes stale

- **WHEN** the target, provider destination, policy, ownership, or approval is no longer current
- **THEN** the host suppresses unauthorized execution or stale result publication as appropriate

#### Scenario: Protected resource

- **WHEN** a target is protected by the host or current enforcement cannot establish eligibility
- **THEN** the host refuses to disclose protected data

### Requirement: Exact-file read

The read_file tool SHALL read one eligible regular file from the approved retained object and return bounded approved contents to the same provider destination only when the contents are valid UTF-8.

#### Scenario: Outside the working directory

- **WHEN** an eligible exact target resolves outside the working directory
- **THEN** approval identifies that fact and the exact target, and disclosure still requires the user's once approval

#### Scenario: Target invalid or replaced

- **WHEN** the host cannot retain or confirm the eligible approved object
- **THEN** the host withholds the result

#### Scenario: Approved file contains invalid UTF-8

- **WHEN** the file passes approval and filesystem checks but the captured bytes are invalid UTF-8
- **THEN** the host withholds the file contents from the provider

#### Scenario: Complete disclosure cannot fit

- **WHEN** the file exceeds the 64 KiB read cap or the complete result would exceed the serialized result budget
- **THEN** the host withholds the contents instead of publishing a partial disclosure

#### Scenario: Same valid conversation continues

- **WHEN** a previously published approved result is needed for continuation
- **THEN** the contents can recur within the same valid conversation and destination without authorizing a new read

### Requirement: Bounded directory listing

The list_files tool SHALL disclose names from an approved directory within traversal and output bounds, with advanced options available only on the supported descriptor-bind profile.

#### Scenario: Default listing

- **WHEN** the user approves a listing without advanced options
- **THEN** the tool lists one directory without following symlinks or crossing mount boundaries and excludes hidden, ignored, protected, and .git entries

#### Scenario: Advanced options available

- **WHEN** the supported Linux amd64 descriptor-bind profile provides advanced listing
- **THEN** the user can approve explicit recursion, hidden or ignored entries, and basename filters, with protected entries and .git still excluded

#### Scenario: Listing reaches a bound

- **WHEN** the listing cannot examine or report the entire requested scope within its limits
- **THEN** the result marks coverage incomplete

### Requirement: Bounded literal search

The search_files tool SHALL perform case-sensitive literal line matching only on the trusted Linux amd64 descriptor-bind profile for an admitted ext4 directory.

#### Scenario: Approved search

- **WHEN** the user approves an eligible directory, literal query, and options
- **THEN** the worker searches eligible UTF-8 regular files up to 64 KiB under traversal and output limits

#### Scenario: Unsupported search parameters

- **WHEN** the query is empty, exceeds 512 bytes, or contains a line delimiter or NUL
- **THEN** the runtime refuses the request before approval

#### Scenario: Search cannot complete

- **WHEN** a bound or coverage limitation prevents traversal or reporting of the entire search scope
- **THEN** the result marks incomplete coverage even if it reports no matches
