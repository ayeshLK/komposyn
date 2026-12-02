# Experimental Chat Conversation Tools Specification

## Purpose

Define bounded client-tool dispatch and approval for temporary plans and structured clarification in the current chat.

## Requirements

### Requirement: Validated and bounded dispatch

The runtime SHALL dispatch only complete, valid calls for tools advertised on a supported client-tool route. It SHALL correlate results to provider call IDs and enforce turn and result budgets.

#### Scenario: Protocol-invalid tool batch

- **WHEN** the provider returns an invalid tool-call completion, malformed or unadvertised call, duplicate call ID, or ID already used in the conversation
- **THEN** the runtime stops the entire turn before executing any call in that batch and sends no provider continuation

#### Scenario: Tool turn reaches a bound

- **WHEN** continuation would exceed eight tool invocations, four provider requests, 256 KiB per serialized result, or 1 MiB of serialized results per turn
- **THEN** the runtime enforces the applicable bound before further execution or publication

#### Scenario: Effect followed by continuation failure

- **WHEN** a completed tool effect is followed by provider failure
- **THEN** the chat retains the effect's recorded activity without automatically replaying it

### Requirement: Action and conversation authorization

Conversation tools SHALL require action authorization and exact current-conversation interact authorization. The runtime SHALL evaluate applicable explicit rules in deny, ask, allow order and ask when authorization is missing.

#### Scenario: Allow once or for the conversation

- **WHEN** the user approves the live request with either offered lifetime
- **THEN** dispatch honors only the approved action, resource, and lifetime

#### Scenario: Denied or redirected

- **WHEN** the user denies or redirects the pending request
- **THEN** the original call does not execute and the provider can continue with a refusal or the user's redirect

#### Scenario: Cancelled

- **WHEN** the user cancels or dismisses the approval with Escape
- **THEN** the turn stops without another provider request

#### Scenario: Permissions revoked or conversation reset

- **WHEN** a pending approval no longer matches the live grant state
- **THEN** the approval cannot authorize execution

#### Scenario: User inspects permissions

- **WHEN** the user opens /permissions during a turn
- **THEN** the chat lists current in-memory grants and allows revocation without undoing completed effects

### Requirement: Temporary plan replacement

The update_plan tool SHALL validate and atomically replace the entire current plan. It SHALL accept up to 32 steps with pending, in_progress, or completed status and at most one in-progress step.

#### Scenario: New valid plan

- **WHEN** the provider proposes a valid complete plan and receives authorization
- **THEN** the chat shows the replacement plan and returns the applied plan within the result budget

#### Scenario: Invalid plan

- **WHEN** the plan has an invalid status, a second in-progress step, a step exceeding 160 Unicode characters, more than 8 KiB of combined step text, or input exceeding 16 KiB
- **THEN** the tool refuses it and retains the previous plan

#### Scenario: Clear plan

- **WHEN** the tool receives an authorized empty plan array or the conversation is reset
- **THEN** the prior plan is cleared

### Requirement: Explicit clarification

The request_user_input tool SHALL wait for an explicit selection, free-text answer, decline, or cancellation for the current request. It SHALL leave permission grants unchanged.

#### Scenario: User submits an answer

- **WHEN** the user selects a suggestion or submits valid free text of up to 4 KiB
- **THEN** the selected or entered answer is returned to the selected model

#### Scenario: Decline or cancel

- **WHEN** the user declines or cancels the clarification
- **THEN** decline returns a declined result that permits continuation and cancellation stops the tool turn

#### Scenario: Bounded prompt

- **WHEN** the provider submits a question over 500 Unicode characters, more than three suggestions, a suggestion label over 80 or description over 160 Unicode characters, more than 2 KiB of combined prompt text, or a request over 4 KiB
- **THEN** the tool refuses it before interaction

#### Scenario: No submitted choice

- **WHEN** a suggestion is focused or the user has not responded
- **THEN** the tool records no answer and waits subject to caller cancellation or deadline
