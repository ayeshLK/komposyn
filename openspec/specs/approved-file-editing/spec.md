# Approved File Editing Specification

## Purpose

Allow users of the experimental chat to review and authorize a bounded text edit to one existing file. Tie each edit to an approved read in the current conversation.

## Requirements

### Requirement: Edit availability

The chat SHALL offer the edit form of `apply_patch` only on a supported client-tool route with a retained local ext4 startup mutation scope on Linux amd64 and trusted Bubblewrap descriptor binding. Execution SHALL require current owner-coverage, scope, policy, service, and cleanup checks.

#### Scenario: Unsupported host or provider route

- **WHEN** the host profile or selected provider route fails the edit availability conditions
- **THEN** the edit form is unavailable

#### Scenario: Working directory changes

- **WHEN** the user changes the chat working directory
- **THEN** the startup mutation scope remains fixed
- **AND** the directory change grants no write access

#### Scenario: Live checks fail

- **WHEN** the edit form is available but a required live check fails
- **THEN** the host refuses the edit

### Requirement: Approved read as edit input

The host SHALL derive the target and original bytes from the current retained receipt for a complete, approved `read_file` result in the same conversation and provider destination. An edit request SHALL contain exactly `read_call_id`, `old_text`, and `new_text`. The `new_text` field SHALL be a string and can be empty.

#### Scenario: Invalid edit request fields

- **WHEN** an edit request omits a required field, supplies a non-string `new_text`, or supplies extra fields such as creation fields
- **THEN** the host rejects the request before edit approval

#### Scenario: Eligible read publishes an edit reference

- **WHEN** the chat publishes a complete approved read and retains it for editing
- **THEN** the exact original read tool-call ID appears as the top-level `read_call_id` field of the structured JSON result body alongside the file contents
- **AND** the full serialized result including the ID fits within both the per-result and per-turn tool result budgets

#### Scenario: Complete read without an edit reference

- **WHEN** a complete read can be published but the file is empty, its contents fall outside the supported text profile, its target falls outside the fixed edit scope, or including its ID would exceed either result budget
- **THEN** the provider receives the complete contents without an edit reference
- **AND** publication without an ID leaves any still-current prior receipt intact

#### Scenario: Multiple eligible reads in one batch

- **WHEN** a published batch contains multiple reads that qualify for an edit receipt
- **THEN** only the last eligible read in the provider's tool-call order can supply a new edit reference
- **AND** if including its ID would exceed either result budget, the batch publishes no new edit reference and preserves any still-current prior receipt

#### Scenario: Receipt no longer applies

- **WHEN** a proposal cites a receipt that was superseded, consumed, expired, or invalidated, or belongs to another conversation or provider destination
- **THEN** the host refuses the proposal before edit approval
- **AND** an edit requires a current receipt

### Requirement: Bounded text replacement

The host SHALL replace one exact occurrence of nonempty `old_text` with `new_text`. The original and complete replacement SHALL each be valid UTF-8 text of at most 64 KiB without NUL bytes.

#### Scenario: Missing or ambiguous match

- **WHEN** the supplied old text matches at zero or multiple start offsets
- **THEN** the host rejects the proposal before requesting edit approval

#### Scenario: Unsupported text or line endings

- **WHEN** either version exceeds the text limits, contains a bare carriage return, or mixes LF and CRLF line endings
- **THEN** the host rejects the proposal before requesting edit approval
- **AND** the host also rejects changes between LF and CRLF when both versions contain line endings

### Requirement: Eligible existing file

The host SHALL permit edits only to eligible existing files within the startup mutation scope.

#### Scenario: File type, ownership, or mode is ineligible

- **WHEN** the target is anything other than an effective-user-owned regular file with exactly one hard link and clear setuid, setgid, and sticky bits
- **THEN** the host refuses the edit

#### Scenario: Required filesystem checks fail

- **WHEN** the host cannot verify that `security.capability`, `security.ima`, and `security.evm` are absent and that append-only, immutable, and verity flags are clear
- **THEN** the host refuses the edit

### Requirement: Explicit approval for one edit attempt

The host SHALL show the exact target, complete diff, and provider destination and require explicit once approval for the proposed edit. A retained read receipt SHALL be usable for at most one edit attempt that reaches approval.

#### Scenario: User approves the displayed edit once

- **WHEN** the user approves the displayed target and diff once, all checks pass, and the replacement differs from the original
- **THEN** the host rewrites the retained file in place with the approved replacement bytes

#### Scenario: Replacement equals the original

- **WHEN** the user approves the edit once, all checks pass, and the replacement equals the original
- **THEN** the host reports success without rewriting the file

#### Scenario: User declines the edit

- **WHEN** the user denies, cancels, or redirects the proposal
- **THEN** the proposed edit does not execute

### Requirement: Stale targets and interrupted writes

The host SHALL recheck the approved target before releasing the write and report the outcome of the single attempt. An interruption after release can leave partial or unknown content. The edit path SHALL never fall back to creation, replay, or rollback.

#### Scenario: Target changes before the final check

- **WHEN** the target is missing, renamed, replaced, or changed at the final check
- **THEN** the host refuses the edit
- **AND** a new attempt requires a fresh approved read and edit proposal

#### Scenario: Edit outcome is partial or unknown

- **WHEN** the edit outcome is partial or unknown
- **THEN** the host reports that outcome and stops the tool turn

#### Scenario: Approved name cannot be reconfirmed after release

- **WHEN** the post-release recheck fails to confirm that the approved name still identifies the retained file
- **THEN** the host reports a separate warning alongside the write outcome, even if it cannot establish a rename
