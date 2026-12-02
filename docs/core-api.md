# Token Logger core API

[Token Logger specs](../openspec/specs/token-logger/) define observable
library behavior. This guide covers package migration and API discovery.

The root Go module is `github.com/ayeshLK/komposyn`; the reusable package is
`plugins/token-logger`. It has no dependency on the standalone CLI.

## Package path

The package moved before 1.0. Replace imports of
`github.com/ayeshLK/komposyn/plugins/library/token-logger` with:

```go
import tokenlogger "github.com/ayeshLK/komposyn/plugins/token-logger"
```

The old path has no compatibility package. Existing databases and stored
records need no migration for this source change. Consumers that set the
deprecated `Version` variable through linker flags must update the symbol to
`github.com/ayeshLK/komposyn/plugins/token-logger.Version`.

Upgrade to a tagged core release containing the new path, and update imports
and linker flags together. For the decision and downstream handoff, see
[ADR 0004](adr/0004-relocate-token-logger-package.md) and the
[relocation record](https://github.com/ayeshLK/komposyn/blob/72bcc60e55bae09a2925518393a85173be3063e5/docs/archive/token-logger-package-relocation.md).

## API discovery and ownership

The supported adapter surface includes domain models, storage and reports,
provider adapters, collection, pricing, diagnostics, project inspection, and
Codex recovery. Use Go documentation against the version you consume for exact
exported declarations and signatures:

```sh
go doc -all github.com/ayeshLK/komposyn/plugins/token-logger
```

Representative calls and operating limits are in the
[project inspection](project-inspection.md),
[diagnostic details](diagnostic-details.md),
[backup recovery](migration-backups.md), and
[Codex recovery](codex-historical-recovery-v1.md) guides. The
[schema reference](data-model.md) lists persisted tables and columns.

Settings, consent, data-directory selection, process lifecycle, and
protocol-v1 transport belong to the standalone
[`komposyn-lg` CLI](https://github.com/ayeshLK/komposyn-lg). Core exposes a
library API and does not load CLI settings or prompt for consent. The module
has published pre-1.0 tags; review API changes against the release consumed
and its compatibility notes.

## Pre-1.0 migration notes

The former core `Settings`, `DefaultSettings`, `LoadSettings`,
`SaveSettings`, and `CollectorPollInterval` helpers were removed; callers should
own application settings or use the standalone CLI. `Store.Migrate` was
removed; open stores with `Open` or `OpenWithOptions`, which own compatibility
checks and migrations. `GitHubIssueDraftURL` was removed because diagnostic
routing is application policy; use the CLI or provide caller-owned routing.
These are source-API changes and do not migrate settings files or databases.
