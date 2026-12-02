# Contributing

Contributions to KompoSyn Core are provided under Apache-2.0; see [LICENSE](LICENSE)
and [NOTICE](NOTICE). Read [AGENTS.md](AGENTS.md) and [SECURITY.md](SECURITY.md)
before changing storage, migrations, provider handling, or security behavior.

## Start with a trial or a focused change

Developers trying the early terminal experience can begin with the
[five-minute trial](docs/harness/first-use.md). Report confusing onboarding,
provider/tool outcomes, or a concrete feature need through
[GitHub Issues](https://github.com/ayeshLK/komposyn/issues/new). Include
version/commit, OS/architecture, provider/auth route, expected behavior, and
sanitized observations. Remove credentials, prompts, responses, private paths,
and account identifiers. Use [private security reporting](SECURITY.md#reporting-a-vulnerability)
for vulnerabilities or sensitive-data exposure.

Contributions can improve the bundled provider adapters, terminal UI,
approval experience, documentation, or independently useful Token Logger.
Explain the user problem and the boundary affected before proposing a broader
runtime. Read the [trial evidence](docs/harness/first-use-evidence.md) so staged
UI captures, source-build live checks, released behavior, and proposals stay
distinct. User-facing behavior changes require corresponding documentation
updates in the same change; the manual
[biweekly documentation review](docs/contributing/documentation-review.md)
catches remaining drift. Use the [manual review procedure and reusable issue
body](docs/contributing/documentation-review.md) to record evidence and assign
the next review.

## Ownership

This repository owns the reusable `github.com/ayeshLK/komposyn` Go module:
domain behavior, APIs, SQLite storage/migrations, adapters, collection, pricing,
diagnostics, and reports. It also contains an experimental memory-only chat
under `internal/harness/` with role-specific model-provider and UI contracts
under `plugins/`, launched from `cmd/harness/` as `komposyn`. This repository
prepares and publishes signed experimental `komposyn` binaries. The production
standalone executable, production settings/consent/onboarding, data-directory
resolution, and JSONL harness transport belong in
[ayeshLK/komposyn-lg](https://github.com/ayeshLK/komposyn-lg).

Keep dependency direction one-way: CLI imports core; core never imports the
CLI. Release Please owns one repository-wide version for module tags and
experimental `komposyn` binaries; `komposyn-lg` remains independently
versioned. Preserve provider-source
privacy, data paths and schema compatibility, protocol-v1 semantics where
core changes affect the contract, and exact machine-readable report values.

## Project direction

KompoSyn follows a component-first approach: contributions should solve a
concrete problem and remain useful and testable on their own. The future
harness, common plugin API, and plugin distribution model remain open. The
temporary chat is an explicitly bounded experiment; do not add session/task
state, transcript persistence, or general plugin loading to it. A
proposal should explain the developer need, component boundary, contract, and
whether independent distribution is useful; no component is required to have
a CLI for consistency alone. Read the [project vision](docs/vision.md) and
founding [issue #41](https://github.com/ayeshLK/komposyn/issues/41) before
proposing broader platform architecture.

## Development and validation

For a behavior change, start from the relevant [main spec](openspec/specs/)
and capture the proposed requirements and verification in an
[OpenSpec change](docs/contributing/development.md#specification-workflow).
Link the GitHub issue when one exists.

Requires Go 1.26.11 or newer. The normal gate is:

```sh
make check
go test -race ./...
```

The CI workflow also runs formatting, `go mod verify`, vet, tests, vulnerability
scanning, and the public standalone CLI test suite against candidate core. The
cross-repository test clones public CLI source without credentials or write
permissions and uses a temporary module replacement in the runner's temporary
copy only. Never commit a `replace` directive.

See [the development guide](docs/contributing/development.md),
[testing guide](docs/contributing/testing.md), and [pull request guide](docs/contributing/pull-requests.md).

## Dependency and compatibility review

Core dependency updates can affect the separately versioned CLI. Review a core
change for exported API compatibility, schema/migration behavior, protocol-v1
compatibility, privacy/security notes, schema/version metadata, and downstream
release validation. A core candidate must pass the standalone CLI suite in CI.
The detailed review and coordinated security-release procedure is in
[standalone compatibility and security](docs/standalone-compatibility-security.md).

## Versioning and releases

Use Conventional Commit prefixes for changes that affect release notes or
versioning. Release Please opens a reviewed repository-wide release PR. The
workflow is manual-only: merge the reviewed PR normally, then explicitly
dispatch Release Please from `master` to create the source tag and release.
Finally dispatch the binary-release workflow with the exact tag and commit to
build, validate, sign, and publish the experimental `komposyn` archives.
Merging the release PR alone does not tag or publish; do not create or move
tags manually. The production `komposyn-lg` CLI retains its separate release
process. Historical combined releases through v0.7.0 remain available; see
[historical release verification](docs/historical-combined-releases.md).

## Change-specific requirements

- **Go source files:** add the standard current-year copyright line and
  Apache-2.0 license header to every new file, matching existing Go sources.
  Keep build constraints below the header with the required blank lines.
- **Storage or migration:** add an immutable numbered migration, update the
  runner and schema contract, and test fresh creation, complete history,
  restoration, backup failure, and migration failure preservation.
- **Provider or collector:** test normalization, malformed input, snapshots,
  cursor behavior, replacement detection, idempotency, source immutability, and
  health outcomes.
- **Pricing or reports:** preserve provenance, unknown/partial semantics, local
  civil-hour grouping, and exact JSON/CSV values.
- **Security or privacy:** describe the threat model, disclosure boundary, and
  data-preservation impact. Do not add telemetry or external transmission
  without an explicit design change and user consent.
- **Workflow:** retain read-only permissions in normal CI, no cross-repository
  credentials, least-privilege release permissions, and immutable Action pins.
- **Documentation:** verify links and examples against the implementation.

Keep PRs focused. Include exact commands and outcomes, summarize compatibility
and privacy impact, and avoid sensitive provider data in examples or evidence.
