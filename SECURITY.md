# Security Policy

## Scope and support

This repository owns the reusable KompoSyn Go module and the experimental
temporary-chat `komposyn` executable, installer, and signed binary releases.
The standalone [komposyn-lg repository](https://github.com/ayeshLK/komposyn-lg)
owns the production executable, settings and consent policy, data-directory
choice, process lifecycle, and JSONL harness transport. Release Please provides
one repository-wide version for core source and experimental binaries;
`komposyn-lg` remains independently versioned and declares its core dependency.
Historical combined releases through v0.7.0 remain available. See
[compatibility and coordinated security releases](docs/standalone-compatibility-security.md).

## Threat model and guarantees

### Token Logger Core

KompoSyn Core is local-first. It reads provider-owned source files but does not
modify them or intentionally store prompts, responses, full transcripts, API
keys, or provider credentials. Normalization, offline catalog loading, and
reporting operate locally.
The database may contain usage counts, timestamps, provider/model/client
identifiers, project/session references, provenance, source hashes, cursors,
registered collector paths, collector state, pricing rules, and sanitized
diagnostics. Registered paths are local administrative data outside the
diagnostic reports. Rely on host filesystem access controls for the database
and its backups. See the [backup and recovery guide](docs/migration-backups.md)
and the [ingestion spec](openspec/specs/token-logger/ingestion/spec.md).

### Experimental chat

Submitted text and approved tool results go to the selected provider.
Approved file contents can recur in valid requests in the same conversation
and provider destination. Review the exact target and destination before
approving a disclosure. Chat history, model selection, continuation data,
discovery results, grants, and request usage remain in memory. The chat persists API-key
profiles and ChatGPT OAuth tokens as plaintext in `~/.komposyn/auth.json` and
UI settings in `~/.komposyn/settings.json`; Unix permissions and Windows
current-user ACLs restrict access. Environment-reference profiles resolve the
value for the operation. The chat does not create a database or send chat usage
to Token Logger.
OAuth authorization URLs are transient inputs to an injected system-browser
capability; progress events, status snapshots, diagnostics, and chat context do
not include them. Auth status reads local metadata without resolving secrets
or contacting a provider. See the [auth spec](openspec/specs/experimental-chat/provider-auth-and-models/spec.md)
and the [configuration guide](docs/harness/README.md#local-configuration).

### Disclosure review

Diagnostics are best-effort sanitized and locally persisted. Review paths,
identifiers, and diagnostic text before sharing. The standalone CLI owns the
review and routing of public issue drafts. Opening a draft URL can send the
diagnostic text to GitHub and expose it in browser history or URL logs. Use
sanitized synthetic fixtures for public reports and private reporting for
suspected vulnerabilities or sensitive-data exposure.

## Reporting a vulnerability

Do not report vulnerabilities in public issues, pull requests, or discussions.
Use the private [KompoSyn Core vulnerability reporting form](https://github.com/ayeshLK/komposyn/security/advisories/new).
If it is unavailable, contact the maintainers privately before disclosure.
Include affected/fixed versions, operating system, reproduction steps, impact,
and prerequisites. Redact credentials, provider transcripts, prompts,
responses, private paths, and unsanitized diagnostics. Do not attach raw
production databases or release credentials.

The repository that contains the vulnerable code owns the advisory. If a core
report affects `komposyn-lg`, coordinate privately with its maintainers before
disclosure so a fixed core tag and compatible signed CLI release are ready
together. For the experimental `komposyn`, coordinate the repository-wide
source tag and signed binary release. The procedure is in
[standalone compatibility and security](docs/standalone-compatibility-security.md).

## Security-sensitive changes

Describe the threat model, preserve least-privilege CI and immutable Action
pins, add regression coverage where practical, and include reproducible
validation. Account for new data fields, persistence paths, and external
requests. Check protection of provider sources, backups, migrations, consent,
uninstall behavior, and release signatures when the change touches them.
Use synthetic data and read-only cross-repository access in candidate
validation. See [CONTRIBUTING.md](CONTRIBUTING.md).
