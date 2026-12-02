# Experimental Chat Conversation

## MODIFIED Requirements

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
