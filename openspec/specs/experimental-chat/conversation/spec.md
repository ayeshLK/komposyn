# Experimental Chat Conversation Specification

## Purpose

Define the terminal text-chat experience and the lifetime of its conversation, configuration, and local state.

## Requirements

### Requirement: Temporary text chat

KompoSyn SHALL support multi-message streaming terminal chat with a selected model without requiring a project, workspace, stored session, or Token Logger database.

#### Scenario: Submit text with a selected model

- **WHEN** the user sends text in an active chat with a valid model selection
- **THEN** the chat sends the submitted text and valid current context to that model and streams the reply

#### Scenario: No model selected

- **WHEN** the user starts a new process
- **THEN** the chat starts empty without a selected model and model selection is available through the terminal picker

#### Scenario: User cancels a turn

- **WHEN** the user cancels while a response is pending or streaming
- **THEN** the terminal stops accepting that turn's late output and excludes its uncommitted response from follow-up provider history

#### Scenario: Provider fails or response is incomplete

- **WHEN** a stream ends without a valid completion
- **THEN** the chat reports the outcome and does not automatically retry or append the incomplete response to follow-up provider context

#### Scenario: Continue after an approved tool call

- **WHEN** the chat continues a valid conversation with an authorized tool result
- **THEN** it sends the result to the selected provider under the current conversation and destination's tool rules

### Requirement: Conversation lifetime

KompoSyn SHALL retain text, native continuation, model selection, discovery, usage, and tool activity only in process memory. On exit it SHALL cancel active work and join its terminal workers during normal shutdown.

#### Scenario: Confirmed model change

- **WHEN** the user confirms a change of provider, profile, or model that resets the conversation
- **THEN** the previous conversation and its grants no longer apply while process-level usage counters remain available

#### Scenario: Restart

- **WHEN** the process exits and starts again
- **THEN** messages, model selection, continuation, discovery, usage, and tool state are absent

### Requirement: Local UI settings

KompoSyn SHALL persist validated UI configuration independently of authentication and conversation state.

#### Scenario: No UI setting

- **WHEN** the settings file or UI selection is absent
- **THEN** the chat selects the bundled tview UI by default

#### Scenario: Invalid setting

- **WHEN** the settings file or explicitly selected UI plugin is invalid or unsupported
- **THEN** KompoSyn reports a configuration error

#### Scenario: Headless configuration check

- **WHEN** the user runs komposyn --check
- **THEN** KompoSyn checks local configuration without starting a chat or creating a chat database

### Requirement: Working directory navigation

The terminal SHALL use its working directory to resolve future relative file requests and treat that directory as navigation context.

#### Scenario: Navigate to a valid directory

- **WHEN** the user submits a valid /cd path
- **THEN** the chat updates its in-memory working directory while retaining the conversation and fixed startup mutation scope

#### Scenario: Navigate without permission

- **WHEN** the directory change succeeds
- **THEN** the change grants no file disclosure or mutation permission

### Requirement: Terminal composition and transcript controls

The terminal SHALL distinguish submitted commands from provider messages and preserve the distinction between the visible transcript and provider context.

#### Scenario: Paste text into the composer

- **WHEN** the user pastes bracketed multiline text, including slash-looking lines
- **THEN** the content is inserted as a draft without submitting a message or running a command

#### Scenario: Clear the visible transcript

- **WHEN** the user presses Ctrl+L
- **THEN** the terminal clears visible transcript text without resetting conversation context, the draft, model selection, or usage

#### Scenario: Copy a reply or transcript

- **WHEN** the user runs /copy or /copy all
- **THEN** /copy selects the latest successfully completed assistant reply and /copy all selects retained visible conversation text including partial output
- **AND** copy preserves plain text and source whitespace and leaves the clipboard unchanged for empty selections

### Requirement: Process-local model usage

The chat SHALL aggregate reported token counts in memory by provider and model across credential profiles, preserving provider-specific token categories and availability.

#### Scenario: Some usage is missing

- **WHEN** a provider reports a metric for some calls while omitting it on others
- **THEN** the corresponding usage metric is marked partial and unsupported metrics remain unknown

#### Scenario: Provider reports cache counts

- **WHEN** OpenAI reports cached reads as a subset of input or Anthropic reports separate uncached and cache counts
- **THEN** the chat preserves the respective categories without counting cached tokens twice
