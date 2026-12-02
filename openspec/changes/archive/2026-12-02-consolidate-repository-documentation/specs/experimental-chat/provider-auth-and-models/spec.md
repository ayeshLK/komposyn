# Experimental Chat Provider Auth and Models

## MODIFIED Requirements

### Requirement: Validated local profiles

The chat SHALL persist validated auth profiles in a protected versioned local file and expose safe metadata through the UI. The host SHALL enforce platform-specific file access and serialize profile updates across processes.

#### Scenario: Validate a new API key

- **WHEN** API-key validation succeeds
- **THEN** the profile can be saved without selecting a model

#### Scenario: Explicit environment reference

- **WHEN** a profile references an environment variable
- **THEN** its value is resolved for the operation and is not copied into persistent configuration

#### Scenario: Invalid or unsafe profile storage

- **WHEN** the auth file is malformed, uses an unsupported schema, or is a symlink or reparse point
- **THEN** the operation fails without replacing existing configuration

#### Scenario: Inspect local status

- **WHEN** the user opens profile status
- **THEN** the view exposes safe connection metadata without resolving credentials or contacting the provider

#### Scenario: File-backed credentials

- **WHEN** a validated profile contains an API key or OpenAI OAuth tokens
- **THEN** the credential values are saved in plaintext JSON under the local file access controls

#### Scenario: Unix credential protection

- **WHEN** the host prepares the credential store directory or saves a credential file on Unix
- **THEN** the directory uses mode `0700` and the saved file uses mode `0600`
- **AND** the host refuses to load a credential file that grants group or other access

#### Scenario: Windows credential protection

- **WHEN** the chat opens an existing credential file or completes a credential update on Windows
- **THEN** the host verifies a protected DACL granting access only to the current user

#### Scenario: Replace a profile document

- **WHEN** the chat persists a validated profile change
- **THEN** it serializes the update with an interprocess lock and writes and syncs the complete document in a protected temporary file before replacing the credential file

### Requirement: ChatGPT OAuth authorization

The chat SHALL validate callback state and identity before saving a ChatGPT OAuth profile and require the returned direct plan-usage permission for discovery and inference.

#### Scenario: Valid identity without plan permission

- **WHEN** OpenAI authenticates the account but omits chatgpt.tokens.use.direct
- **THEN** the UI shows the account connected with plan usage disabled and sends no discovery or inference on that profile

#### Scenario: Refresh succeeds

- **WHEN** an operation uses an OAuth profile eligible for refresh
- **THEN** the host serializes the exchange and persists rotated credentials before completing that refresh

#### Scenario: Refresh outcome ambiguous

- **WHEN** the host cannot determine whether the provider rotated the token
- **THEN** it preserves the saved credentials, marks reconnection required, and avoids automatically resubmitting that refresh token

#### Scenario: OAuth disconnect

- **WHEN** the user disconnects the account
- **THEN** the host attempts remote revocation and clears local tokens, with status distinguishing confirmed revocation from local-only removal

#### Scenario: Open the OAuth authorization flow

- **WHEN** ChatGPT sign-in needs to open its authorization URL
- **THEN** the host passes that URL to the browser-opening capability without including it in progress events, status, or chat context
