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

## Observe Core operations

Create a caller-owned mailbox with `NewDiagnosticObserver` and pass it to
`OpenWithObservation(path, options, observer)`. Then consume the receive-only
`observer.Events()` channel; Core does not close it, and the caller owns
draining and consumer teardown. Capacity zero selects 64; explicit capacities
range from 1 through 256.

An observed open can fail schema preflight and return a nil `Store` while a
safe failure event remains queued in the observer. Drain queued events even
when opening fails. This is transient observation, separate from persisted
diagnostic details.

```go
func openObserved(path string) (*tokenlogger.Store, error) {
    observer, err := tokenlogger.NewDiagnosticObserver(0)
    if err != nil {
        return nil, err
    }
    store, openErr := tokenlogger.OpenWithObservation(path, tokenlogger.OpenOptions{}, observer)
    for {
        select {
        case event := <-observer.Events():
            _ = event // Handle or forward the event in the caller's application.
        default:
            if openErr != nil {
                return nil, openErr
            }
            return store, nil
        }
    }
}
```

Import `tokenlogger` from
`github.com/ayeshLK/komposyn/plugins/token-logger` for this example.

## API compatibility

`DiagnosticContractVersion` is independent of SQLite schema,
`DiagnosticReport`, project inspection, and harness protocol versions.
Existing diagnostic and collector JSON encodings remain unchanged. The exact
exported declarations are documented by Go package documentation. See the
[Core API inventory](core-api.md#api-discovery-and-ownership) and the observer
integration above for supported types and methods.
