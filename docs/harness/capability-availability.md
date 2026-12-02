# Temporary chat capability availability

The [signed v0.18.0 release](https://github.com/ayeshLK/komposyn/releases/tag/v0.18.0)
was published from `66117946278121bd7d593129d636c2656ad19570`. It includes the
conditional filesystem tools listed below. The current source also includes
[PR #371](https://github.com/ayeshLK/komposyn/pull/371), which places the retained
`read_call_id` in the structured read result body. The v0.18.0 binary can
accept an edit proposal, but a model that cannot recover the ID from provider
protocol metadata may be unable to supply the reference. Use a build containing
the fix for the [optional edit trial](first-use.md#5-optionally-edit-one-synthetic-linux-file).

## Authentication routes

| Route | Chat protocol | Client tools |
|---|---|---|
| OpenAI API key or explicit key environment reference | Responses | Supported |
| OpenAI ChatGPT sign-in | Responses with ChatGPT plan permission | Supported for models in the selected profile's account catalog |
| Anthropic API key or explicit key environment reference | Messages | Supported |
| Anthropic subscription sign-in | No bundled integration | Unavailable |

The [provider auth spec](../../openspec/specs/experimental-chat/provider-auth-and-models/spec.md)
defines route selection and continuation. Route support is a provider protocol
contract. The host still evaluates each call and its authorization.

## Capability matrix

| Capability | Route and host conditions | Approval |
|---|---|---|
| `update_plan`, `request_user_input` | Supported client-tool route | Exact conversation action and resource |
| `read_file` | Supported route, inspected trusted Linux backend, working directory, and retained-object enforcement | Once for the exact file and provider destination |
| `list_files` | Supported route and trusted Linux enforcement for the selected directory. Recursive and filtering options require the supported Linux amd64 descriptor-bind profile | Once for the directory, effective options, and provider destination |
| `search_files` | Supported route, trusted Linux amd64 descriptor binding, complete owner coverage, and eligible ext4 directory | Once for the directory, literal query, options, and provider destination |
| `apply_patch` creation | Supported route, Linux amd64, local ext4 startup scope, trusted Bubblewrap descriptor binding, and live host checks | Once for the exact target, complete proposed contents, and provider destination |
| `apply_patch` editing | Same host profile as creation and a complete eligible approved read from the same conversation and provider destination | Once for the exact target, complete diff, and provider destination |

See the [conversation tools spec](../../openspec/specs/experimental-chat/conversation-tools/spec.md),
[filesystem disclosure spec](../../openspec/specs/experimental-chat/filesystem-disclosure/spec.md),
[creation spec](../../openspec/specs/experimental-chat/approved-file-creation/spec.md),
and [editing spec](../../openspec/specs/experimental-chat/approved-file-editing/spec.md) for inputs,
scope checks, refusals, and outcome semantics.

## Runtime and UI reasons

The runtime snapshot carries read, creation, and edit availability separately,
alongside the two conversation tools, through the UI client contract. Reasons
distinguish an unknown or unsupported provider route from missing host backend,
missing authorization/enforcement composition,
and a capability not registered in the current build. A route that supports
tool protocol is not thereby authorized to execute tools. The compact header
shows a concise availability reason, and `/help` shows the full sanitized
reason and recovery guidance where one is known. Unknown provider support stays
unavailable; the runtime does not switch routes or billing methods.

Availability text is safe for display and excludes credential values, account
details, and private paths. Backend diagnostics can contain private paths, so
the UI reports generic setup guidance. Authorization, exact-target once
approval, and sandbox enforcement remain authoritative at dispatch time.

## Evidence and remaining work

- The [ChatGPT OAuth protocol assessment](../archive/harness/openai-chatgpt-oauth-tool-protocol.md)
  records the scoped live plan and clarification checks and the reported
  exact-file read, cancellation, and denial on one account, model, and host.
- Native records cover [exact reads](issue-215-completion-tracking.md),
  [listing](../archive/harness/issue-317-completion-tracking.md), [search](../archive/harness/issue-318-search-completion.md),
  [creation](issue-321-native-acceptance.md), and
  [editing](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157).
  They use the recorded Linux hardware, backend, and source profiles. The
  edit case used normal chat dispatch, a scripted provider, and the real worker.
- [Release assets](https://github.com/ayeshLK/komposyn/releases/tag/v0.18.0)
  establish signed binary publication independently of native feature or
  live-provider evidence. The [historical index](../archive/README.md) links
  the underlying studies and release records.
