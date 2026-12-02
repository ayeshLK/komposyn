# Core diagnostics contract v1

The [diagnostics spec](../openspec/specs/token-logger/diagnostics/spec.md)
defines the supported classifications, observer behavior, bounds, and persisted
evidence contract.

## Instrumentation coverage

Observed Store opens report controlled failures from schema preflight,
SQLite setup, backup, and migration boundaries. Store-backed imports and
collection observe supported source, parser, persistence, and collector
failures. Direct adapter discovery without a Store has no observer.

Poll and run summaries have separate correlation scopes and bounded condition
keys. Source references are opaque to the current Store handle. Parser offsets
are representative bounded samples, and run summaries omit parser positions.
Transient observer events and persisted diagnostic details have separate
lifecycles. See [persisted details](diagnostic-details.md) for local inspection
and review.

## API compatibility

`DiagnosticContractVersion` is independent of SQLite schema,
`DiagnosticReport`, project inspection, and harness protocol versions.
Existing diagnostic and collector JSON encodings remain unchanged. The
exported declarations are documented by Go package documentation. Use the
[Core API inventory](core-api.md#api-discovery-and-ownership) to locate
supported observer types and methods.
