# Experimental temporary chat

`komposyn` is an experimental terminal experience for developers trying an
early agent-harness direction and contributing feedback. Exchange text, ask
for a temporary plan, and inspect explicit tool approvals. Start with the
[five-minute guided trial](first-use.md), or use the
[installation guide](../installation.md) for signed binaries.

This repository bundles OpenAI and Anthropic adapters under
`plugins/model-provider/`, a role-specific UI contract under `plugins/ui/`,
and in-memory coordination under `internal/harness/`. These experimental
boundaries support replacing the UI and composing provider adapters; they do
not provide general plugin loading or a stable universal plugin API.

The workflow is: start KompoSyn, open `/model`, add an OpenAI API key or
choose **Continue with ChatGPT**, or add an Anthropic API key; choose a
discovered model and exchange text messages. ChatGPT plan authorization is
separate from API-key billing. No project,
workspace, session, task, SQLite database, MCP server, or Token Logger process
is required. The selected model, messages, provider continuation data,
discovery results, and per-request usage exist only in memory and are cleared
when the process exits.

**Add New Provider** shows a direct list with authentication requirements:
**OpenAI — ChatGPT sign-in or API key** and **Anthropic — API key required**.
Use ↑/↓ and Enter, or press **o** for OpenAI or **a** for Anthropic. Escape or
**c** returns to model selection. Claude subscription sign-in is unavailable
in KompoSyn; an Anthropic connection requires an API key. OpenAI offers a
separate choice between ChatGPT sign-in and an API key.

For a short guided trial, start with the [five-minute walkthrough](first-use.md),
including the provider/auth/platform table and read-disclosure limits. It
targets experimental v0.16.0. The [demo and verification record](first-use-evidence.md)
separates staged UI captures, prior source-build live evidence, and pending
current-release live validation.

The dated [capability availability matrix](capability-availability.md)
records route/authentication evidence, remaining verification, and the runtime
reasons shown when a capability is unavailable. Unknown support remains
unverified rather than being treated as a provider restriction.

## Build and run

From the repository root, build the executable with its intended name:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tmp/komposyn ./cmd/harness
/tmp/komposyn
```

These flags match the static, stripped release profile. An unstripped
development binary can exceed the Linux worker's 14 MiB image bound and leave
`read_file` unavailable even on a trusted backend.

To install it in the Go bin directory:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$(go env GOPATH)/bin/komposyn" ./cmd/harness
```

Bare `go install ./cmd/harness` produces a binary named `harness`, so it is
not the documented installation path. Release builds are prepared with
[`scripts/build-release.sh`](../../scripts/build-release.sh) and published only
through the manual workflow described in
[release verification](../release-verification.md); no binary is committed
to source control.

For a signed binary installation, use the
[experimental CLI installation guide](../installation.md).

For headless configuration inspection, run `komposyn --check`. `--auth-file`
and `--settings-file` select alternate paths for tests or isolated runs; they
do not accept credential values. Startup creates no chat database.

The auth and settings stores expose a host-owned protection hook. The shipped
chat wires those stores to a host sandbox composition before loading their
contents. The six-clause bounded exact-file disclosure policy is accepted, and
Stages 1–5 plus the Stage 6 runner/lifecycle implementation are merged.
The read-focused #215 milestone is closed after reviewed shipped-worker snapshot
and study-worker descriptor evidence on the recorded Linux amd64/Bubblewrap
0.9.0 environment. See the [closure and evidence limits](https://github.com/ayeshLK/komposyn/issues/215#issuecomment-6771210816).
The focused `read_file` capability is now wired to the retained Linux worker
path on explicitly supported client-tool routes when the trusted Bubblewrap
backend and all lifecycle interfaces are available. Relative read requests are
resolved against the working directory. Individually approved exact targets may
be outside it when host eligibility checks permit; the approval shows the
resolved target and provider destination and identifies outside targets. Each
read requires a separate explicit once approval naming the provider/model/profile.
The bytes are sent to that provider and may recur in the same valid conversation;
approval does not permit a second read. Choosing or changing the working
directory grants no read access.
Auth/settings protected identities remain denied;
provider-source reads, unavailable backends, and unsupported routes remain
unavailable. Creation remains separately gated to its measured profile. Merged
PR #367 extends `apply_patch` with single-file editing on the same Linux amd64,
local-ext4, trusted Bubblewrap descriptor-bind profile. Creation keeps its
`{"path":"relative/file","content":"..."}` request and refuses an existing
destination. Editing uses
`{"read_call_id":"...","old_text":"...","new_text":"..."}`; the host
derives target and original bytes from the complete `read_file` result approved
in the same conversation and provider destination. The old text must match
exactly once. Before execution, the approval shows the exact target and
complete diff and requires an explicit once decision. A missing, renamed,
replaced, or changed target at the final check requires a fresh
approved read and proposal. The retained file is rewritten in place; an
interrupted write can leave partial or unknown content. A detected post-release
name change is reported separately. There is no replay or rollback. Other
mutations and shell remain unavailable. The edit acceptance passed on the
supported Ubuntu/ext4 profile with a scripted provider, normal chat dispatch,
and the real Bubblewrap worker; it does not establish live-provider or
cross-platform acceptance. See the [#322 closeout](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157). The launch directory is shown as the working
directory and is the base for relative read requests; it does not grant read
permission.

A successful `read_file` result may include its complete contents without a
`read_call_id`. Such a result is available for discussion but cannot authorize
an edit. Only the current receipt ID can be proposed: a later eligible read
replaces the prior receipt, and consumption, expiry, or invalidation makes an
ID stale. Request a fresh explicitly approved read when no current ID is
available. Scoped native acceptance for outside-working-directory reads is
complete under [issue #278](https://github.com/ayeshLK/komposyn/issues/278),
with the trusted run pinned to `434542a9d77f202c94182867974afe27bf0b86c6` and
archive SHA-256 `7190ef4e90f86716bc20f91e3bb7131a3dd75c8a5c6f86ea2f6e6876081b9b9b`.
Six broader study cases remain inconclusive and one remains unavailable; this
does not establish general sandbox or production readiness. See the [#278
evidence record](https://github.com/ayeshLK/komposyn/issues/278#issuecomment-6798370362),
[composition admission and sandbox service](composition-admission-sandbox-service.md),
[protected owner integration boundary](read-broker-owner-integration.md), and
[real-store native acceptance criteria](read-broker-real-store-native-acceptance.md).
The closure disposition, follow-up boundaries and Stage 6 evidence
contract are in the [#215 closure and acceptance record](issue-215-completion-tracking.md).
The integrated native feasibility runner covers recursive listing options,
nested ignore/glob behavior, entry/output limits, descendant
movement/replacement, owner rotation, mount boundaries and worker cleanup. The
accepted run and profile-specific limits are in the [#317 completion and
evidence matrix](issue-317-completion-tracking.md); runner and reproduction
details are in the [Stage 6 runner guide](issue-215-stage6-runner.md).
The bounded `search_files` implementation, merged-source native acceptance,
and ext4-scoped availability are tracked in the [#318 search completion
record](issue-318-search-completion.md).

Use `/cd <path>` in chat to change the working directory for future relative
file requests. The path may be absolute or relative to the current working
directory; `~` expands to your home directory. Paths with spaces and Unicode
are accepted as written. A directory change preserves the current
conversation and does not grant read permission. The working directory only
provides relative-path context; it does not set the read-eligibility boundary.
The terminal also shows the trusted launch directory as a separate, fixed
creation scope. `/cd` and conversation reset do not change that scope. This is
informational only; selecting or displaying a directory grants no access or
write permission. Creation is registered by the merged source only for Linux
amd64 with a retained local ext4 startup scope and trusted Bubblewrap
`ro-bind-fd` worker profile. A source build from merged master can expose it
when the selected provider route supports client tools and host/profile checks
pass. Registration
does not establish current owner, scope, or cleanup readiness; the Service
checks those again for each operation. Distributed binaries contain creation
only when built from a release that includes the merge; merge alone does not
publish a release. Existing reads keep their independent target and approval
rules.

Mutation design is tracked separately in
[issue #267](https://github.com/ayeshLK/komposyn/issues/267).
The source-level `F_SETLEASE(F_WRLCK)` candidate observations and their limits
are recorded in the [existing-file edit feasibility study](file-lease-revision-binding-study.md).
The scoped negative research disposition for existing-file editing was
accepted when #320 closed on 2026-11-19 after PR #340. That closeout records
the evidence available at that date; PR #367 later implemented a separate
bounded in-place edit path. See the [#320 closeout record](issue-320-closeout.md).
Its accepted design boundary is recorded in
[ADR-0010](../adr/0010-propose-approved-entry-replacement-for-file-editing.md).
Creation has an accepted boundary and reviewed bounded
stage/no-replace mechanism, and PR #359 merged the profile-gated shipping
composition. See the [mutation deferral and resumption conditions](mutation-deferral.md).
Discovery remains delivered in its supported profiles. The #320 disposition
predates the mechanism later implemented by PR #367. Current source builds can
register its bounded single-file edit on Linux amd64/local ext4 with trusted
Bubblewrap descriptor binding after live host checks. Tagged binaries include
editing only when built from a release containing the merge. Milestone #315 is
closed; #267 tracks broader mutation work. The accepted [editing boundary
record](../adr/0010-propose-approved-entry-replacement-for-file-editing.md)
supersedes only ADR-0007's exact-object and strict revision-at-effect
requirements; PR #367 implements the accepted bounded in-place profile.

The [editing mechanism proposal](editing-replacement-mechanism-proposal.md)
compares concrete replacement primitives and specifies a candidate protocol,
metadata/cleanup proof gaps, completion inspection and one bounded internal
retry. It remains a historical design record for the staged-replacement
candidate; merged PR #367 instead implements the accepted bounded in-place
rewrite path. See its implementation and native evidence in the [#322
closeout](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157).

The [runtime file object and approved-save decision](runtime-file-object-saves.md)
records the accepted creation boundary from merged PR #343: coordinate runtime
objects, request save-time approval and require fresh decisions for detected
conflicts, with an explicit residual external-write race. The
[creation mechanism proposal](creation-mechanism-proposal.md) records the Linux
stage-plus-no-replace mechanism accepted through PRs #346–#349. The [creation integration protocol](creation-integration-protocol.md)
records the read barrier, owner-coverage contract, and typed approval path
implemented and enabled on the supported profile through PR #359. The earlier
disposable prototype has behavioral lifecycle evidence recorded in
[issue-321 lifecycle acceptance](issue-321-lifecycle-acceptance.md) and historical
scoped native evidence. The accepted [startup-directory creation scope decision](../adr/0009-startup-directory-creation-scope.md)
selects the fixed CLI startup directory and existing subdirectories, with
composition-owned protected-resource coverage and per-file once approval.
The gated owner/scope implementation is merged in PRs #352–#354. The PR #355
candidate has 17 measured native cases on trusted Linux amd64/ext4 with
Bubblewrap `ro-bind-fd`. After PR #356 corrected the mount fixture's root
generation, an exact-candidate rerun again measured 17 passes; the supplied
scope had no pre-existing nested mount, leaving that case unavailable and the
aggregate `native_unavailable`. A follow-up on exact current-master source
`c0af7cda7bbbce3de289367af9e468ea8bea73df` measured all 18 cases passing,
including refusal at a real nested-mount boundary; see the [issue #321 native
acceptance record](issue-321-native-acceptance.md#nested-mount-boundary-follow-up).
PR #359 wires normal chat to register creation only on the measured
host/startup profile. Its exact activation path has complete native acceptance:
all 18 cases passed, including mount-boundary refusal. The complete
[exact-candidate native record](issue-321-native-acceptance.md#shipping-composition-candidate-mount-boundary-follow-up-2026-11-25)
preserves the full provenance and profile limits. PR #359 merged as
`32ae327bd44e4581fbf65933f7f5b02afb9ad67c`; this is source delivery, not a
new binary release. Creation remains unavailable on other profiles and when
live owner, scope, policy, service, or cleanup checks fail.

The experimental named SQLite VFS read-only probe and its writable/SHM
limitations are documented in the [named VFS feasibility prototype](sqlite-named-vfs-prototype.md).
The separate Linux/amd64 generated-ABI write-barrier experiment is documented
in the [writable object-barrier prototype](sqlite-writable-object-barrier-prototype.md).
It is an isolated synthetic study and does not enable writes in KompoSyn stores.
The follow-up study of modernc SQLite's WAL shared-memory open, pin and mapping
order—and why its raw syscall hook is not a production authorization API—is in
the [WAL/SHM feasibility report](sqlite-wal-shm-feasibility.md).
The proposed owner-aware exact-object callback contract, coordination order,
Token Logger route coverage, and future acceptance matrix are in the
[SQLite owner-aware hook design](sqlite-owner-aware-hook-contract.md). This is
design-only; production SQLite owner integration and filesystem tools remain
unavailable.

The proposed first sandbox composition, trusted owner coverage states,
unknown-data refusal boundary and staged typed-read path are described in the
[initial sandbox composition design](initial-sandbox-composition.md). The
auth/settings lifecycle and pre-consumption admission seam are implemented in
the [composition admission and sandbox service](composition-admission-sandbox-service.md).
Generic filesystem access remains closed except for the separately gated,
once-approved exact-file, bounded directory-listing, and profile-gated
single-file creation capabilities.
The reviewed #243 native service-fixture result, its provenance, and the
checkout-safe reproduction runner are recorded in
[composition native acceptance](read-broker-composition-native-acceptance.md)
and [`scripts/native-acceptance/`](../../scripts/native-acceptance/README.md).
The accepted unregistered exact-file policy and implementation stages are
recorded in the [read implementation plan](read-broker-unregistered-read-implementation-plan.md).
Recursive listing and its explicit filters are supported only on trusted Linux
amd64 with Bubblewrap's measured `ro-bind-fd` worker-image bind mode, successful
fixed-worker composition, and a supported client-tool route. Other architectures
and bind modes remain unavailable. Every listing requires once approval for the
exact directory, effective options, and provider destination. Broad reads,
other mutations, and shell remain unavailable. Existing-file editing is
separately conditional on the merged PR #367 composition and its profile gates;
tagged binaries require a release containing the merge. Creation is a separate
once-approved capability limited to the supported profile below.

The issue #316 `list_files` capability lists one selected directory level,
with hidden and `.git` names omitted, bounded
`.gitignore` rules applied, symlinks left unfollowed, and protected aliases
filtered before provider disclosure. Unavailable backend or owner coverage
keeps it unavailable; there is no fallback. Its fixed limits are 10,000
examined entries, 1,000 returned names, 64 KiB of result content, and five
seconds. A result carries examined/returned counts and an `incomplete` flag.
The Stage 6 study includes synthetic checks for directory movement and
replacement, protected hardlink aliases, owner rotation before provider
handoff, worker cleanup, and a real bind-mounted child directory. The mount
case creates a separate outer user and mount namespace, verifies distinct
mount IDs, and confirms that listing exposes only the direct mountpoint name,
not the mounted directory's marker. The outer fixture supplies a
digest-checked copy of the already trusted Bubblewrap binary by file descriptor
and has Bubblewrap create it at a namespace-root-owned path. The nested worker
inherits the fixture's already established user and network namespaces while
retaining private mount, PID, IPC, and UTS namespaces. The outer fixture grants
`CAP_SYS_ADMIN` only inside its isolated user namespace to establish those
nested namespaces. This study-only launch omits `--unshare-user`,
`--disable-userns`, and `--unshare-net`; the nested worker drops capabilities,
then its post-bootstrap seccomp denies network calls, `unshare`, `setns`, and
process-like `clone`. The report records these profile differences. This
exception is limited to the disposable mount-boundary study. A parallel search
fixture puts matching content below a distinct mounted child and verifies that
recursive search excludes it while returning an unmounted matching control.
The report retains backend trust diagnostics when a check refuses. These cases
require a trusted-host run against the exact clean commit; if the outer
namespace cannot be established, the mount result is recorded unavailable and
listing remains disabled. No cross-platform support is claimed.

## Local configuration

The default paths are `~/.komposyn/auth.json` and
`~/.komposyn/settings.json`. Paths can be overridden with the flags above.
The auth file remains at schema version 1. OAuth uses the existing schema
without a version bump; older API-key and environment-reference profiles remain
readable. It stores API keys and OpenAI OAuth tokens as plaintext JSON under the
same private-file boundary. On Unix the directory is
restricted to `0700` and files to `0600`; on Windows it applies a protected
ACL granting access to the current user. Writes use a private temporary file,
an interprocess lock, and atomic replacement. Symlinks/reparse points,
malformed files, duplicate profile IDs, invalid fields, and unsupported
versions fail without replacing the existing configuration. Existing
API-key/environment profiles load unchanged alongside OAuth profiles.

Example credentials file (use a real key only in your private home directory):

```json
{
  "schema_version": 1,
  "credentials": [
    {
      "id": "openai-personal",
      "provider": "openai",
      "label": "Personal OpenAI",
      "routing": { "organization": "<optional-org-id>" },
      "auth": { "type": "api_key", "api_key": "<OPENAI_API_KEY>" }
    }
  ]
}
```

OpenAI profiles may specify `organization` and `project` routing values.
Anthropic profiles do not accept routing metadata. An explicit environment
reference can use `"auth": { "type": "env", "env": "OPENAI_API_KEY" }`;
its value is resolved for the operation and is never copied into the file.
The API key is masked during entry. Profile metadata and UI snapshots never
contain credentials. Removing an API-key profile removes only the local
reference and does not revoke the provider key.

## Continue with ChatGPT

In `/model`, choose **Add New Provider → OpenAI → Continue with ChatGPT**.
KompoSyn starts a short-lived listener on `127.0.0.1`, opens the system
browser, and uses Authorization Code with PKCE. It validates the returned
OpenID token before saving a profile. Initial registration uses the
`dynamic_agent_client` entrypoint; KompoSyn stores the issued client ID with
the verified account, along with a stable local host ID. Returning sign-in
reuses that registration and checks that the verified subject still matches.
The account is not added or changed until callback state, code exchange, and
identity validation succeed. Sign-in itself sends no chat prompt.

The requested `chatgpt.tokens.use.direct` permission authorizes eligible
Responses API usage through the selected user's ChatGPT plan. A valid account
login without that returned scope is shown as signed in with plan usage
disabled; no model discovery or inference is sent until the user reconnects
and enables plan usage. Eligibility and limits remain controlled by OpenAI.
Use **Manage Providers** to reconnect, disconnect while retaining the
registration, remove the registration, or open ChatGPT Settings → Usage.
Disconnect clears local tokens even if remote revocation cannot be confirmed;
KompoSyn reports that distinction and directs the user to ChatGPT Settings.

OAuth access, refresh, and retained ID tokens are stored in the protected
`auth.json` file. UI metadata never includes tokens. Refresh rotates access and
refresh tokens under the auth store's interprocess lock and does not change the
profile identity, selected model, or in-memory chat. Removing the local profile
does not delete the OpenAI registration.

Refresh uses the stored token expiry as-is and applies a separate 90-second
refresh lead when deciding whether to renew. Cancellation can stop a caller
while it waits for the store lock. Once the token exchange starts, the auth
manager gives it an independent 15-second deadline and persists a successful
replacement before releasing the lock. A canceled chat remains canceled: it
does not start inference or append a completed turn. On normal CLI shutdown,
refreshes waiting to start are canceled and started exchanges are drained
within the CLI's 20-second shutdown window. Process termination or an
ambiguous network/timeout failure can still lose a replacement if the provider
rotated the token but the response was not received. When KompoSyn observes an
ambiguous exchange failure, it preserves the saved credentials, marks the
profile as requiring reconnection, and will not submit that refresh token
again automatically. If the process terminates before that state is saved, the
provider may have rotated a token that KompoSyn cannot recover; the user may
need to sign in again. Confirmed temporary OAuth rejections preserve the
credentials without marking the outcome unknown. Chat credential reads happen
outside the chat mutex and use cancellable, bounded lock waits so snapshots and
cancellation stay responsive while another process owns the auth-file lock.

Settings contain only the schema version and UI plugin selection:

```json
{
  "schema_version": 1,
  "ui": { "plugin": "tview" }
}
```

An absent file, `ui` block, or `ui.plugin` defaults to `tview`. Explicit empty,
unknown, malformed, or unsupported values fail clearly. Extra top-level and
UI fields are preserved when settings are saved. Schemas are in
[`schema/harness-auth.schema.json`](../../schema/harness-auth.schema.json) and
[`schema/harness-settings.schema.json`](../../schema/harness-settings.schema.json).

## Using `/model`

`/model` opens a filterable picker. Its first three actions remain visible
while filtering:

- **Add New Provider** asks for a provider and one of its advertised auth
  methods. API-key entry remains masked and is checked with model discovery;
  ChatGPT sign-in returns to the picker after successful identity validation.
  Neither path selects a model automatically.
- **Refresh Models** fetches catalogs for each saved profile and shows partial
  failures alongside successful results.
- **Manage Providers** displays safe method/account/status metadata and lets
  users replace API keys or reconnect/disconnect OAuth profiles without
  revealing credentials.

Models are keyed by provider, credential profile, and provider model ID.
OpenAI's model-list endpoint reports identifiers and ownership, not text-chat
capabilities. Anthropic's catalog provides display metadata but not the
compatibility guarantee this chat needs. Catalog entries therefore have
**unknown** compatibility; the picker explains this and actual Responses or
Messages requests report unsupported access without automatic fallback.
Model names are not used to infer capability or context limits. Both adapters
send plain text, one system instruction, and streaming. On provider/auth routes
that explicitly support client tools, the executable registers
`update_plan` and `request_user_input` behind centralized approval. OpenAI
API-key Responses, Anthropic Messages, and the documented OpenAI ChatGPT OAuth
Responses route support these tools. Runtime can select only OAuth models
returned by that account's catalog; the live cycle below covers one account
and model. When the trusted Linux read backend is
available, supported routes may additionally advertise `read_file` as described
above. One-file creation is separately available in merged source only on
Linux amd64/local ext4 with trusted Bubblewrap `ro-bind-fd` and passing live
owner, scope, policy, service and cleanup checks; tagged binary availability is
separate. See the [creation lifecycle and evidence record](issue-321-lifecycle-acceptance.md).
Existing-file editing is registered by the merged PR #367 composition only
when its host/profile checks pass; tagged binaries include it only when built
from a release containing the merge. Process and network tools remain
unavailable. OpenAI requests set
`store: false`; Anthropic requests use Messages. OpenAI API-key
requests retain the configured output-token bound and encrypted reasoning
continuation. The ChatGPT plan route follows the current SIWC preview subset:
it sends the required full input array with `store: false` and `stream: true`,
and omits unsupported `max_output_tokens` and API-key-only fields. KompoSyn
does not enforce its API-key output-token bound on this route. It never
silently switches between ChatGPT plan billing and an API key.

For OpenAI streaming replies, completed `response.output_item.done` items are
retained in output order. When a completed terminal response contains an empty
output array, validated completed items provide native continuation; visible
text alone is never used to invent replay data. Incomplete, conflicting, or
gapped item sequences remain rejected.

After a completed request, a follow-up includes the current conversation's
completed user/assistant turns and provider-native continuation data. A failed,
canceled, refused-without-replay-data, truncated, or unsupported response is
not added to provider continuation history. Partial text remains visible in
the current UI, is marked interrupted/failed, and is never resent automatically.
When an OpenAI response is rejected as unsupported, the status may include a
fixed diagnostic code such as `openai.response_completed.status_in_progress`.
These codes identify a bounded rejection branch; they contain no response text,
provider IDs, credentials, URLs, or arbitrary provider values. They exist to
support safe bug reports and are not persisted.

Only one request runs at a time. While busy, Enter preserves the draft; Ctrl+C
or `/cancel` cancels the request. Changing provider, model, or profile after
messages requires confirmation and clears the in-memory chat. Canceling that
confirmation preserves the selection and chat. Restart begins with no selected
model and an empty conversation while saved settings/credentials remain.

The composer suggests `/model`, `/help`, `/cancel`, `/exit`, `/permissions`,
`/plan`, and `/copy` from the same
command definitions used for dispatch. Type `/` and narrow the prefix, use
Up/Down to highlight a suggestion, Tab to complete it, Enter to run the
highlighted command, or Esc to dismiss suggestions while keeping the draft.
Command input is dispatched as a command and is never sent as provider text.
`/permissions` shows temporary tool grants for this conversation, including
their opaque IDs, operation, scope, lifetime, and origin. Select a grant and
press Enter (or its `r` shortcut) to revoke it, or clear all grants. Revocation
prevents future dispatch and invalidates pending approvals; it does not undo a
completed effect or promise to stop running work.

### Conversation-local tools

The experimental executable offers two conversation tools on routes that
explicitly support client tools: OpenAI API-key Responses, Anthropic Messages,
and OpenAI ChatGPT OAuth Responses. OAuth model availability still comes from
the selected account's catalog. Each tool requires
the normal action and resource authorization. The resource is the exact opaque
ID of the current conversation, with once or current-conversation approval;
these grants cannot authorize filesystem, process, or network access. The
approval dialog and `/permissions` label this scope as “current conversation.”

`update_plan` replaces the entire current plan atomically. Each of at most 32
steps has a `step` string (up to 160 Unicode characters) and one of `pending`,
`in_progress`, or `completed`; at most one step may be in progress. The plan
input is limited to 16 KiB and 8 KiB of combined step text. An empty plan clears
the current plan. `/plan` opens the full plan; the compact plan pane also shows
it in chat. Plans exist only in memory and are cleared on confirmed
conversation reset and process shutdown.

`request_user_input` asks one question (up to 500 Unicode characters) and may
offer up to three suggested answers. Suggestions never count as answers until
chosen. The user can choose a suggestion, enter free text, or explicitly
decline. A decline returns the typed `declined` outcome and the model may
continue without an answer. Cancel or Escape returns `cancelled` and stops the
turn without another provider request. No default, timeout, or silence is
treated as a response. Free-text answers are returned exactly as submitted,
up to 4 KiB, and are sent to the selected model. Clarification does not grant,
revoke, or widen permissions. Its wait follows caller cancellation and
deadlines, not the provider request timeout. `/permissions` remains reachable
while clarification is open; returning preserves any answer draft for that
request. From the answer editor, Shift+Tab focuses the question, arrow keys or
PageUp/PageDown/Home/End scroll it, and Tab returns to the editor.

Both tools share the runtime limits described below: eight invocations, four
provider requests, 256 KiB per serialized result, and 1 MiB of result envelopes
per turn. Tool activity distinguishes approval, authorization, execution, and
the final outcome. Updating a plan is an in-memory conversation effect, not a
persistent task, project, session, or goal.
Outside an active suggestion list, Up/Down in the composer recalls previously
submitted questions. Up moves toward older questions; Down moves toward newer
ones and restores the draft that was present before browsing. Recalled text can
be edited and is sent only when Enter is pressed. This history stays in memory
for the current CLI run, including across Ctrl+L and model switches; it is not
saved to disk. Blank submissions, slash commands, and unsent drafts are not
added to history. Up/Down still navigate slash suggestions while that list is
open. Provider forms and model lists keep their own arrow-key behavior.

Tab and Shift+Tab move between the picker
filter, provider actions, and model choices. Provider actions and model rows
have separate headings in the same searchable picker; headings are not
selectable rows, and actions remain available while filtering.

The compact banner shows the KompoSyn name, build version, and selected model;
before selection it says **No model selected**. User turns have a `You:` label
and a blank line separates each question from its answer. Transcript text uses
the terminal’s normal foreground and background rather than fixed gray, so it
follows the terminal’s light/dark palette without an assistant role label.
Provider and user text is rendered as literal text, including markup-looking
sequences.

### Copying replies and terminal text

Run **`/copy`** to copy the latest successfully completed assistant reply as
plain text. The target remains available after Ctrl+L and while a later reply
streams or fails; it changes only after another reply completes successfully.
Run **`/copy all`** to copy the retained visible conversation text, including
partial assistant output, without role labels, UI notices, visual wrapping, or
composer contents. Source whitespace, newlines, Unicode, and code indentation
are preserved. Empty copy requests leave the system clipboard unchanged.

Copy uses an available native clipboard helper on local macOS, Linux, Windows,
or WSL sessions. Helpers receive text through standard input and run outside the
UI event loop. If a local helper is unavailable or fails, the UI requests a
terminal clipboard write through OSC 52. A successful helper exit confirms its
write; OSC 52 status confirms only that the terminal request was sent, since
terminals, remote sessions, and multiplexers may block it. The UI never reads
the clipboard or copies credential-form contents. Ctrl+Y is not a copy
shortcut.

Bracketed terminal paste inserts text into the draft. Multiline content,
including slash-looking lines, is text only; paste never submits a request or
runs a command. The composer wraps and shows several draft lines; review the
draft and press Enter yourself to submit. Normal terminal paste remains
available without clipboard read access. Drag over transcript text to select
and copy on release; double-click selects a word and triple-click selects a
logical line. Escape clears the selection. Ctrl+C copies an active selection;
otherwise it keeps its request-cancel behavior. To use terminal-native
selection, press **Ctrl+T** to release mouse capture, select text, and use the
terminal's Copy action (often Ctrl+Shift+C on Linux). Press Ctrl+T again to
restore UI mouse controls.

When an injected tool runtime needs approval, KompoSyn places a focused panel
over the conversation and shows every missing action and resource requirement.
For a file read, the scrollable details show the complete exact target, the
provider/model/authentication profile destination, one-read scope, sensitive
content warning, and that approved content may recur in this conversation.
The chat remains visible behind the panel. Tab moves between the details and
the vertical action list, so every choice remains reachable on narrow
terminals. Allow is not focused by default; it requires moving to the actions
and explicitly choosing **Allow once**. Choose **Deny**, **Cancel turn**, or
**Do something else** with an instruction to redirect the model. Each new read
still needs its own once approval. Escape in the main approval panel cancels
the turn; Escape from the redirect form returns to approval with the draft
preserved. If the request expires while a subview is open, KompoSyn returns to
chat and does not reopen it from stale callbacks.

`/permissions` remains available during a turn to inspect or revoke temporary
grants; OAuth permission metadata is separate. Returning from that view restores
approval only while its request remains active. Revocation blocks future
dispatch but does not roll back completed effects or claim to terminate
running work. Tool activity shows awaiting approval, authorized, running, and
finished states, with the typed outcome and truncation status. Tool prompts,
plans, grants, and activity exist only in memory. The two bundled conversation
tools are always available on supported routes. The host-backed `read_file`,
`list_files`, and `search_files` capabilities are conditional on their reviewed
Linux enforcement profiles and require separate once approval per invocation.
Search additionally requires an ext4 target directory. Creation and existing-file
editing are separately conditional on their measured profiles and once approval.
Editing also requires a complete approved read in the same conversation and
provider destination. Tagged binaries expose these later capabilities only if
built from releases containing their merges. Other filesystem mutations,
process, web, and image tools remain unavailable. See the
[capability availability guide](capability-availability.md) for profile limits.

The first keyboard event after a dialog appears is consumed to prevent a
composer key already in flight from accepting an option.

### Token usage

Input, output, cached-read, and cache-write token counts accumulate in memory
for each provider/model pair for the lifetime of the process. Credential
profiles for the same provider/model are grouped; account and profile details
are not shown. Switching models clears conversation continuation after
confirmation but does not clear usage. Ctrl+L clears only the visible transcript
and its render buffer; an active reply continues from the point it was cleared,
and the draft, selected model, continuation context, and usage remain. Usage
from failed or interrupted provider calls is included when reported. Unknown
metrics remain unknown; if some calls report a metric and others omit it, the
shown count is marked partial. OpenAI input counts include cached-read tokens,
so cached-read is a subset of input. Anthropic reports uncached input separately
from cached-read and cache-write; those values remain separate. KompoSyn does
not add cache categories to input or count them twice. Unsupported cache metrics
stay unknown, not zero. The exact counter values are retained internally.

Counts always use compact integer formatting (`1K`, `1.2K`, `1M`, `2.5M`).
Exact integer counters remain internal; there is no display-format toggle.
On terminals at least 100 columns wide, the
28-column usage pane shows one provider/model row at a time; Ctrl+N and Ctrl+P
cycle through rows. PageUp and PageDown scroll within a row so long IDs and
compact or partial metric values remain reachable. Below 100 columns the pane
collapses; Ctrl+U reveals one model row above the composer while leaving input
available. Ctrl+N and Ctrl+P cycle rows, and PageUp/PageDown scroll its details.
Ctrl+U collapses the compact view again. On wide terminals, Ctrl+U toggles the
side pane. Resizing applies the automatic wide/narrow layout; the
wide-terminal manual expanded/collapsed choice is retained across resizes.
Usage is not persisted and disappears when the process exits.

## Implementation boundaries

- `plugins/model-provider/` holds the experimental provider contract and
  bundled OpenAI Responses / Anthropic Messages adapters.
- `plugins/ui/` holds the experimental UI lifecycle/client contract;
  `plugins/ui/tview/` owns the initial terminal presentation and picker.
- `internal/harness/auth/` owns credential validation, safe persistence, and
  scoped resolution. `internal/harness/auth/openai/` owns browser attempts,
  OIDC validation, refresh, and disconnect; provider plugins receive only the
  credential for the current operation and own their HTTP wire behavior.

Authentication is composed explicitly by provider and stored auth method.
Discovery and chat use the same profile-resolution registry; status inspection
returns sanitized connection and permission metadata without refreshing or
resolving secrets. Login progress is typed and UI-independent, and sensitive
authorization URLs are delivered only to an injected browser-opening
capability. See the [Phase 2 auth boundary](phase-two-auth-boundary.md).
- `internal/harness/model/` aggregates discovery and temporary selection.
- `internal/harness/runtime/` coordinates in-memory requests and replay-safe
  history without opening a database.
- `internal/harness/ui/` adapts that coordinator to the configured UI.
- `cmd/harness/` explicitly registers bundled implementations.

The JSON Schemas and runtime validation are versioned independently of Token
Logger's database schema. No chat or usage history is written to Token Logger.

See [phase-one architecture](phase-one-architecture.md),
[security notes](phase-one-security.md), and the
[phase-one acceptance status](phase-one-status.md). The final
[issue #164 acceptance matrix](issue-164-acceptance.md) maps the remaining
reliability, lifecycle, UI, and platform checks to their test evidence and
records unverified cases and explicit limits.

Implementation follows the official [Sign in with ChatGPT open-source flow](https://developers.openai.com/siwc/token-sharing-open-source),
[preview limitations](https://developers.openai.com/siwc/token-sharing-open-source/preview-limitations),
[account and session guidance](https://developers.openai.com/siwc/token-sharing-open-source/profiles-and-sessions),
and [UI/UX guidance](https://developers.openai.com/siwc/ui-ux-guidelines).
# Filesystem enforcement foundation

KompoSyn conditionally registers the bounded Linux filesystem capabilities
`read_file`, `list_files`, and `search_files`, each gated on its reviewed
trusted Bubblewrap profile and complete host-owned lifecycle. Search is
restricted to the measured Linux amd64 descriptor-bind profile and ext4 target
directories. These tools follow the approved opened-object contract; concurrent
namespace changes mean it does not promise strict live pathname containment.
Creation and existing-file editing are separately available in source on their
measured profiles. Editing requires Linux amd64/local ext4, trusted Bubblewrap
descriptor binding, the fixed startup mutation scope, a supported route, and
live owner/scope/policy/service/cleanup checks. Tagged binaries include these
capabilities only when built from releases containing the relevant merges.
Other filesystem mutations and shell remain unavailable.
See the [filesystem enforcement foundation](filesystem-enforcement-foundation.md)
and [enablement policy and evidence](filesystem-enablement-policy.md) for
guarantees, counterexamples, protected-path policy proposals, root-selection
UX proposals, and requirements for any later tool enablement.
The [Linux sandbox feasibility study](sandbox-feasibility-study.md) is
disposable research infrastructure only; its native tests are separate from Go
unit/race tests. Read evidence is limited to the specifically recorded native
environment; it does not establish mutation or shell enforcement. The
[sandbox direction and implementation gates](sandbox-design-proposal.md) record
the later object-authority target and distinguish it from the historical strict
pathname-containment gate in the earlier policy.

The [issue #319 Gate A report](issue-319-gate-a.md) records the selected
creation-broker startup and confinement investigation. Its synthetic
pre-protection descriptor control found that a proc-fd opened before a
dumpability transition remains usable afterward; the capture host was
ineligible for Yama mode 2/3 acceptance. Creation remains unavailable, and no
Gate B work is authorized by that report. This describes the #319 investigation
only; a different reviewed creation mechanism and supported-profile activation
were delivered later in PR #359.
The [accepted #319 research closeout](issue-319-closeout.md) consolidates the
direct-create, `O_TMPFILE`, and Gate A counterexamples without claiming that
all unprivileged creation is impossible. The independent [initial #320 editing
design](issue-320-editing-design.md) records why current file-lease evidence
does not provide revision-bound edit authority. Issue #319 is closed as
negative research; #320 is closed as scoped negative editing research. The
creation conclusions apply to those candidates at their measured revisions;
PR #359 later delivered creation in source for its documented profile. Editing
was unavailable under #322 when this research was recorded. PR #367 later
implemented and natively accepted the bounded in-place path on its documented
profile; current-source eligibility remains profile-gated, and tagged binaries
require a release containing the merge. See the current [#322 edit closeout](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157)
for implementation and native acceptance. The [editing-boundary ADR](../adr/0010-propose-approved-entry-replacement-for-file-editing.md)
records the earlier design boundary and supersedes ADR-0007's exact-object and
strict revision-at-effect requirements; it selects no mechanism or enablement. The decision records are [accepted
ADR-0006](../adr/0006-proposed-negative-closeout-for-tested-file-creation-candidates.md)
and [ADR-0007](../adr/0007-proposed-exact-revision-bound-file-editing-contract.md).

The [brokered read feasibility harness](read-broker-feasibility.md) provides an
experimental host-owned protected-object registry and fixed Bubblewrap worker.
The memory-chat host composition now uses that coordinator for auth/settings
registration and cleanup, but its independent unknown-data gate refuses generic
reads before descriptor release. The study command's bounded separate-process
namespace actors cover selected-root and parent relocation, target replacement,
a late protected alias, and a moved protected directory child. Those source
scenarios do not count as native evidence until the selected revision runs with
a trusted Bubblewrap backend. Protected-owner rotation, mount boundaries, a
protected-ancestor race, and descendant cleanup remain limited or pending in
that historical study. Current source separately enables conditional reads,
listing and search under their operation-specific Stage 6 boundaries above.
See the [scenario matrix](read-broker-native-actor.md)
and follow the [manual read-broker runner guide](read-broker-manual-runner.md) to produce a
bounded, checksummed archive from a normal Linux host terminal.
The [owner inventory and admission note](read-broker-owner-inventory.md)
records the Token Logger/provider lifecycle gaps and explains why a complete
synthetic fixture profile does not establish production coverage.
The [issue #321 production owner-profile foundation](issue-321-owner-profile.md)
records the fixed trusted chat owner declarations and startup-scope snapshot.
PR #359 merged the profile-gated creation registration in source; live scope
identity and movement checks remain authoritative for each operation.

## Native study prerequisite

The brokered-read study is experimental. Both its native worker and the
conditional chat read path require a trusted, system-installed Bubblewrap at the
absolute path `/usr/bin/bwrap`, usable user/mount/PID/IPC/UTS/network namespaces,
and the worker's seccomp support. The harness validates the executable and its
path before running probes; it does not search `PATH`, install or upgrade
Bubblewrap, change host permissions, or retry with weaker isolation. The
release installer does not include Bubblewrap. Missing, untrusted, incompatible,
or host-blocked prerequisites leave the worker unavailable; the study records
that as unavailable evidence, not a pass. Never run the study as root or change
ownership/host security settings to get past the trust check. See the
[manual native-validation runner](read-broker-manual-runner.md) for the exact
prerequisites and evidence handling.
