# Tasks

## 1. Establish the spec baseline

- [x] 1.1 Confirm `consolidate-repository-documentation` is archived and its four deltas are in the main specs. Check the archived record and run strict main-spec validation before editing the guides.
- [x] 1.2 Compare tracked `docs/` paths against the design inventory. Account for paths added or changed since the pinned revision and record affected inbound links, published anchors, and runner or workflow dependencies.
- [x] 1.3 Trace unique behavior in each affected guide to an owning requirement or record why the claim is obsolete. Verify the project inspection and diagnostic limits against source and focused tests, and validate the change strictly after adding any other verified gaps.

## 2. Trim current documentation

- [x] 2.1 Keep data-model.md as the complete table and column reference, remove duplicate behavioral contract prose there, and link it to identity, storage, and pricing specs. Link migrations.md to the schema reference and verify entry-point navigation.
- [x] 2.2 Shorten architecture, vision, and chat capability material. Verify that a reader can reach the chat procedures, tool and provider contracts, and release-specific evidence from the root README and docs index.
- [x] 2.3 Trim the Core API, diagnostics, project inspection, migration, backup, and Codex recovery guides. Review the remaining examples against exported APIs and confirm that local handling and recovery procedures remain findable.
- [x] 2.4 Update navigation in root guides and `docs/README.md`. Verify contributor checks, installation, backup and recovery, and release verification are reachable.

## 3. Reduce historical copies

- [x] 3.1 Replace eligible archive copies with immutable references and update the historical index, related guides, and OpenSpec links. Verify each pinned path and relevant anchor, and record why any local copy is needed.
- [x] 3.2 Verify the eight published forwarding pages and the `#candidate-assessment` destination. Check additional published links found in the inventory and preserve their paths or verified replacements.
- [x] 3.3 Verify retained raw evidence is byte-identical, runner inputs and instructions still resolve, and numbered ADRs and signed artifact references remain reachable.

## 4. Verify the complete change

- [x] 4.1 Run strict change and main-spec validation, local link and anchor checks, and `git diff --check`. Report before and after tracked path counts and any retained compatibility paths that affect the result.
- [x] 4.2 Confirm the diff contains documentation and OpenSpec artifacts only. Run `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `make check`.

## Workflow follow-up

- After review and merge, sync these deltas into the main specs and archive this change.
- Verify the synced requirements preserve the existing scenarios and pass strict validation.
