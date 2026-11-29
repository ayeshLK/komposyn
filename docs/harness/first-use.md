# Five minutes with the experimental chat

Try a text exchange, a temporary plan, and an explicit tool approval. You need
an interactive terminal, an installed `komposyn`, network access, and an
eligible provider account. The basic trial does not need a workspace,
Bubblewrap, or file access. Allow about five minutes after installation and
provider sign-in; account setup can take longer.

The latest published release checked on 2026-11-29 is **v0.17.0**. Start
with the [installation guide](../installation.md), then return here. This is
an experimental terminal experience, with in-memory conversations rather than
a mature coding assistant. The v0.17.0 binary can conditionally read one exact
file on an eligible Linux host, but predates directory listing, search,
creation, and editing. Current `master` source contains those later changes;
a source build or installed binary must include the relevant merge before the
capability appears. v0.18.0 is the expected next release, but is not yet
published. The optional edit trial below therefore requires current source or
a future release containing PR #367, plus its Linux host checks. Shell and web
tools are unavailable.

![Historical staged v0.16.0 terminal demonstration: text exchange, update_plan approval, and a three-step temporary plan. Synthetic ChatGPT OAuth profile on Linux amd64; no provider contacted.](demo/first-use.png)

This screenshot records the v0.16.0 interface only; it does not show the
filesystem capabilities added later in source.

The [demo and verification record](first-use-evidence.md) identifies the staged
v0.16.0 capture and historical checks separately. The numbered instructions
below guide a current install through text, plan and clarification, with
optional Linux filesystem trials where the installed build and host support
them. A real model's wording and tool choices can differ. The latest release
is v0.17.0; it predates listing, search, creation, and editing. Merged source
contains these changes, but a published binary offers them only after a release
built from source containing each change. See the
[capability matrix](capability-availability.md) for route evidence, host gates,
and acceptance limits.

## 1. Start and choose a model

Run `komposyn`. For a source build on Linux/macOS, run:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tmp/komposyn ./cmd/harness
/tmp/komposyn
```

The stripped build matches the release worker profile. An unstripped development
binary can exceed the 14 MiB worker image bound and leave reads unavailable.

Before connecting, note that validated API keys and OAuth tokens persist as
**plaintext** in a private local auth file, protected by Unix permissions or
the Windows current-user ACL. Conversations, plans, tool grants, and selection
stay in memory. Submitted text and approved tool results go to the selected
provider. Use synthetic content throughout this trial.

Open `/model`, choose **Add New Provider**, and add an OpenAI API key,
**Continue with ChatGPT**, or an Anthropic API key. Saved profiles remain
available on restart, but you must explicitly choose a model each run.
**Refresh Models** updates discovery; **Manage Providers** manages profiles.
Discovery does not imply that a listed model supports chat or tools. Failed
requests do not switch your account or billing route automatically.

| Provider and auth | Chat route | Conversation tools | Filesystem tools in current `master` source |
| --- | --- | --- | --- |
| OpenAI API key or explicit key environment reference | Responses | Planning and clarification | Conditional `read_file`, `list_files`, `search_files`, `apply_patch` create/edit |
| Anthropic API key or explicit key environment reference | Messages | Planning and clarification | Same host-gated capabilities; no live-provider edit journey is claimed |
| Continue with ChatGPT | Responses, separate plan authorization | `update_plan` and `request_user_input` for models in the selected profile's account catalog; live verified on one account/model | Same host-gated capabilities for catalog-listed models; live exact-file read verified on one host, edit not live-provider tested |
| Unknown/unsupported route | No compatibility guarantee | Unavailable | Unavailable |

This table describes current `master`, not every installed binary. Released
v0.17.0 includes conditional reads but not listing, search, creation, or editing.
Those later capabilities require a source build containing their changes or a
published binary built from such a source revision. Ordinary chat and supported
conversation tools work on Linux, macOS, and Windows without a read backend.
Native read evidence is limited to recorded
Linux amd64/Bubblewrap 0.9.0 profiles; arm64 builds and macOS/Windows tests do
not establish filesystem enforcement. The ChatGPT OAuth live results are
limited to one account/model and one trusted Linux host. API-key and
Anthropic live provider checks and broader platform checks remain pending.
ChatGPT login must grant plan-usage permission before discovery or inference;
a successful identity login alone is insufficient.

## 2. Exchange text and try a plan

Submit: “Compare two sorting algorithms in one sentence.” Text streams into
the transcript; submit a follow-up after completion. Only one request runs at a time. Ctrl+C
or `/cancel` cancels it; Enter while busy preserves the draft. Failed or
canceled partial replies remain visible but are not automatically reused as
completed conversation context. Changing provider, profile, or model after
messages asks for confirmation and clears the conversation if confirmed.

On any supported route above, try: “Use update_plan to propose three steps
for comparing two sorting algorithms. Do not access files.” Tool use depends on the selected
model. Each plan update replaces the whole temporary plan; `/plan` opens it.
An empty plan clears it. Plans are not saved tasks.

For this trial, inspect the `update_plan` approval and its current-conversation
scope, then explicitly choose **Allow once**. Allow is not focused by default:
Tab moves from details to actions; move to Allow once and press Enter. The
first key after the dialog appears is consumed to avoid accidental acceptance.
Success means the plan appears and `/plan` shows its steps. If the model replies
with prose instead, ask it to use `update_plan`; prose alone does not exercise
tool approval. If the route or model rejects the request, record the outcome
without switching billing routes to conceal it.

The approval dialog lists action and resource requirements. Choose **Allow
once**, **Allow for conversation** when offered, **Deny**, **Do something
else** with an instruction, or **Cancel turn**. Escape cancels the turn.
Conversation grants authorize only the displayed conversation operation.
Open `/permissions` to inspect/revoke individual grants or clear all of them,
including while approval or clarification is pending. Revocation blocks future
dispatch and retires pending authority; it cannot undo completed effects or
recall data already sent.

## 3. Answer a clarification

Try: “Use request_user_input to ask whether I prefer an example or an
explanation.” Approve the tool if prompted. Choose a suggestion or submit free
text; suggestions and silence never count as answers. **Decline** lets the
model continue with a declined result. **Cancel** or Escape stops the turn
without another provider request. Your submitted answer goes to the selected
model. `/permissions` remains reachable without losing the answer draft.

## 4. Optionally disclose one synthetic Linux file

The v0.17.0 release includes the conditional read capability. Later releases
or source builds must still pass the same host checks. The release installer
does not install Bubblewrap. The read path requires a
trusted system executable at `/usr/bin/bwrap`, usable namespaces and seccomp,
and successful host inspection and owner registration. KompoSyn does not
search PATH, weaken isolation, or repair host security settings. Missing or
refused prerequisites leave reads unavailable while chat remains usable.

Start KompoSyn from a disposable directory containing a UTF-8 file with only
synthetic text. The launch directory appears in the chat header and supplies
the base for relative file requests. Starting in that directory grants no read
permission. Ask the model to read the synthetic file by its relative path. If
a read is proposed, inspect the
three disclosure facts before choosing
**Allow once**:

- **Read target:** the complete resolved exact file, including any outside-working-directory notice.
- **Read approval:** this single read, with its sensitive-data warning; each new read needs approval.
- **Provider destination:** the selected provider, model, and authentication profile receiving the contents.

For example, create only a disposable `trial.txt` containing
`KOMPOSYN_SYNTHETIC_TRIAL`, and ask: “Read trial.txt with read_file and repeat
its marker.” Verify the displayed destination before approving. You can choose
Deny or Cancel turn instead. Success requires the tool result and follow-up,
not a model guessing the marker. Do not use a real configuration or project file.

Each read needs its own approval; no directory-wide or
conversation-long read grant is offered.

Use `/cd <path>` to change the base for later relative requests. Paths can be
absolute or relative to the current working directory, may contain spaces or
Unicode, and accept `~` as home-directory shorthand. Invalid paths leave the
current directory and command draft intact. A directory change keeps the
conversation and does not add file permission. Relative paths use the current
working directory as context. An individually approved exact target may be
outside that directory when host eligibility checks permit it. See the
[capability matrix](capability-availability.md) for current route and backend
conditions.

The worker reads one retained regular file with a 64 KiB bound. Protected
auth/settings objects and aliases, unsupported provider-source access, unsafe
objects, incomplete protection coverage, and unavailable backends refuse the
operation. Oversized, truncated, invalid-text, stale, or canceled captures
are withheld from provider disclosure. It does not browse directories.

Unregistered files are not comprehensively classified: they may contain
secrets. Approved contents leave your machine for the displayed provider and
may recur in later requests in that valid conversation without another read.
Approval binds the opened object; concurrent renames mean it does not promise
continuous containment beneath the live root pathname. Do not approve
sensitive files. See [data handling](phase-one-security.md) and the
[native evidence limits](issue-215-completion-tracking.md).

## 5. Optionally edit one synthetic Linux file

This section requires a source build containing PR #367 or a published release
built from source containing that change. For the source build command in
step 1, use a checkout at `master` or another revision containing PR #367.
The v0.17.0 binary cannot edit files. Editing is offered only on Linux amd64
when the startup mutation scope is on local ext4, trusted Bubblewrap descriptor
binding is available, and live owner
coverage, scope identity, policy, Service, and cleanup checks pass. The selected
provider route must support client tools. `/help` reports whether editing is
currently available and the host reason when it is not. If the host is
ineligible, keep using chat without editing.

Create a disposable UTF-8 file under an existing local ext4 startup directory,
then launch KompoSyn from that directory. `/cd` changes relative path lookup;
it does not change the fixed startup mutation scope.

```sh
trial_dir="$(mktemp -d /path/on/local-ext4/komposyn-edit-trial.XXXXXX)" &&
cd "$trial_dir" &&
printf 'status: before\nowner: synthetic\n' > edit-trial.txt &&
/tmp/komposyn
```

Replace `/path/on/local-ext4` with a directory on the eligible ext4 filesystem.
The chained setup prevents a failed `mktemp` or `cd` from writing the fixture
in another directory. Step 1's source-build command creates `/tmp/komposyn`;
for a compatible installed release, replace the final command with
`komposyn`. Start a fresh process, choose the provider and model with `/model`,
then ask it to read `edit-trial.txt` with `read_file`. Do not put credentials
or real project data in this fixture. Inspect the **Read target**,
**Read approval**, and **Provider destination**, then choose **Allow once**.
The read and edit must use the same conversation and provider destination.

After the approved read result is available, ask: “Use `apply_patch` to change
only `status: before` to `status: after` in the file I just approved. Do not
create a file.” For this fixture, the approval should identify the actual
`edit-trial.txt` target and show this complete diff (with the selected provider,
model, and profile in place of its placeholder):

```text
Edit "<trial_dir>/edit-trial.txt" for "<provider/model/profile>" (32 → 31 bytes). Complete diff:
- "status: before\n"
- "owner: synthetic\n"
+ "status: after\n"
+ "owner: synthetic\n"
```

Check the exact target, full diff, and provider destination, then choose
**Allow once** only if the proposal matches. The host requires `old_text` to
match at exactly one offset in the approved read; the provider does not choose
a path or provide the base bytes.

Verify the result locally from the disposable directory, for example in a
second terminal:

```sh
cat edit-trial.txt
```

The expected contents are `status: after` and `owner: synthetic`. If the target
is missing, renamed, replaced, or changed at the final check, the edit is
refused; read it again and review a fresh proposal. An interruption during the
in-place write can leave partial or unknown contents. Inspect the file locally
before deciding what to do next; the tool does not replay or roll back an edit.

The native acceptance for this path used a scripted provider through normal
chat dispatch and the real Bubblewrap worker on the supported Ubuntu/ext4
profile. It is not live-provider edit validation. Candidate CI passed release
build validation for six target platforms; that is not evidence of signed
v0.18.0 installers. See the [#322 closeout](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157),
[candidate CI](https://github.com/ayeshLK/komposyn/actions/runs/46177539719),
and [capability matrix](capability-availability.md).

## 6. Copy, inspect usage, and exit

Bracketed multiline paste inserts a draft without submitting or executing
slash-looking lines. Review it and press Enter to submit. Drag to select text
and copy on release; Ctrl+C copies an active selection, otherwise it cancels
the active request. `/copy` copies the latest completed reply; `/copy all`
copies retained visible conversation text. Ctrl+T toggles mouse capture for
terminal-native selection. Clipboard-helper success confirms a local write;
OSC 52 fallback confirms only that a terminal clipboard request was sent.

The usage display retains known, partial, and unknown counts. Narrow terminals
use a compact layout; Ctrl+U reveals usage and Ctrl+N/Ctrl+P page its rows. Ctrl+L clears the visible
transcript, not provider context or usage. `/exit` ends the process.

Messages, plans, permissions, roots, tool activity, model selection, discovery,
usage, and provider continuation exist only in memory. Restart starts an empty
chat. Validated auth profiles and UI settings persist in
`~/.komposyn/auth.json` and `~/.komposyn/settings.json`. Credentials and OAuth
tokens are **plaintext**, protected by private Unix permissions or the Windows
current-user ACL, not encryption. Upgrades/uninstall preserve configuration,
Token Logger data/backups, and the separate `komposyn-lg` executable.

Rename/deletion, shell commands, web/image tools, multimodal input, resumable
conversations, persistent tasks, MCP, and general plugin loading are
unavailable. Directory listing, search, creation, and editing still depend on
a build containing their implementation and the host gates described above.
Future releases and broader platform support are not promised by this guide.

Report ordinary problems in [GitHub Issues](https://github.com/ayeshLK/komposyn/issues)
with version/commit, platform, auth method (no keys or tokens), sanitized
outcome, and synthetic reproduction steps. Omit prompts/responses, private
paths, raw diagnostics, and databases. Report suspected security or sensitive
data exposure through the [private vulnerability form](https://github.com/ayeshLK/komposyn/security/advisories/new),
following [SECURITY.md](../../SECURITY.md).
