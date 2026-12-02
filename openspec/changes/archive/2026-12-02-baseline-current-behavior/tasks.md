# Tasks

## 1. Establish the baseline

- [x] 1.1 Verify that the source checkout matches the Git tree of merged revision `76debf1` and record that revision in the [proposal](proposal.md).
- [x] 1.2 Capture the seven Token Logger capabilities. Cross-check the delta scenarios against the Core API and the corresponding schema, identity, import, collector, report, diagnostic, and recovery tests.
- [x] 1.3 Capture the five experimental chat capabilities and use the existing approved file editing spec for editing. Cross-check route gates, user approvals, and refusal and continuation behavior against the runtime, provider, tool, sandbox, and terminal UI tests.
- [x] 1.4 Capture signed distribution requirements and check the version, tag, artifact, and installer contracts against the release workflows and installation guide.
- [x] 1.5 Document the capability boundaries and evidence sources in the [design](design.md).

## 2. Verify the baseline

- [x] 2.1 Run `openspec validate baseline-current-behavior --strict` and verify that the proposal names exactly the 13 delta specs.
- [x] 2.2 Project the 13 deltas into a temporary main-spec tree with approved file editing and run `openspec validate --specs --strict` there.
- [x] 2.3 Run `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `make check`.
