# Tasks

## 1. Establish the source baseline

- [x] 1.1 Record the scope and reference revision in the [proposal](proposal.md). Verify that the revision includes the original edit implementation and retained read ID fix.
- [x] 1.2 Check the [delta spec](specs/approved-file-editing/spec.md) against the runtime and filesystem service. Cross-check receipt publication and expiry, exact-match replacement, once approval, stale targets, and interrupted writes against the existing [read authority tests](../../../../internal/harness/runtime/read_authority_test.go), [runtime edit tests](../../../../internal/harness/runtime/rewrite_prototype_test.go), and [service edit tests](../../../../internal/harness/sandbox/rewrite_prototype_linux_test.go).
- [x] 1.3 Record the implemented approval boundary and reported native evidence in the [design](design.md). Verify the scope against the [capability guide](../../../../docs/harness/capability-availability.md).

## 2. Verify the baseline

- [x] 2.1 Validate the change with `openspec validate baseline-approved-file-editing --strict`.
- [x] 2.2 Run the repository checks with `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `make check`.
