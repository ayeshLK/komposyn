# KompoSyn documentation

The [root README](../README.md) introduces KompoSyn and the
[OpenSpec main specs](../openspec/specs/) define implemented behavior.

## Try the terminal experience

- [Installation](installation.md) covers signed installs, upgrades, removal, and platform prerequisites.
- [Five-minute trial](harness/first-use.md) covers model selection, text, plans, and approval.
- [Harness guide](harness/README.md) covers source builds, terminal controls, and configuration.
- [Capability availability](harness/capability-availability.md) maps tools to the supported routes, host profiles, and evidence.
- [Chat data handling](../SECURITY.md#experimental-chat) describes what persists and what goes to the selected provider.
- [Chat specs](../openspec/specs/experimental-chat/) and [approved file editing](../openspec/specs/experimental-chat/approved-file-editing/spec.md) define the behavioral contracts.

## Project and Token Logger core

- [Vision](vision.md) and [architecture](architecture.md) describe project direction and component ownership.
- [Core API](core-api.md), the complete [schema-19 table and column reference](data-model.md), and [Token Logger specs](../openspec/specs/token-logger/) cover Go integration and behavior.
- [Migrations](migrations.md), [backup recovery](migration-backups.md), and [Codex recovery](codex-historical-recovery-v1.md) cover storage operations.
- [Project inspection](project-inspection.md), [diagnostic details](diagnostic-details.md), [diagnostics API](diagnostics-contract-v1.md), and [pricing catalog](pricing-catalog.md) cover operational evidence and maintenance.
- [Collector measurements](collector-performance-baseline.md) provide reproducible performance and correctness evidence.

Use the [standalone CLI documentation](https://github.com/ayeshLK/komposyn-lg/tree/master/docs)
for production `komposyn-lg` commands, settings, consent, and protocol-v1 transport.

## Contributing and releases

- [Contributing](../CONTRIBUTING.md), [agent instructions](../AGENTS.md), and [security policy](../SECURITY.md) define repository workflows.
- [Development](contributing/development.md), [testing](contributing/testing.md), [pull requests](contributing/pull-requests.md), and [documentation reviews](contributing/documentation-review.md) cover checks and review.
- [Release verification](release-verification.md), [distribution spec](../openspec/specs/komposyn-distribution/spec.md), and [standalone compatibility](standalone-compatibility-security.md) cover publication and downstream coordination.
- [Historical combined releases](historical-combined-releases.md) cover verification of earlier signed artifacts.

## Historical records

[ADRs](adr/) record design decisions. The [historical index](archive/README.md)
collects earlier plans, feasibility studies, acceptance evidence, and release
records. The [first-use evidence](harness/first-use-evidence.md) identifies the
version of the staged screenshot and the scope of live and native checks.
