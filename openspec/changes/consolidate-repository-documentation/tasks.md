# Tasks

## 1. Confirm the inventory and references

- [x] 1.1 Reconcile the [file dispositions](design.md#file-dispositions) with `git ls-files docs` at the implementation checkout. Record a disposition for new paths and confirm that every tracked path appears once.
- [x] 1.2 Record inbound paths and anchors from docs, root guides, archived OpenSpec changes, runner and test instructions, workflows, and relevant published references. Verify that every merge, move, and removal candidate has a destination or a pinned historical reference before editing its links.

## 2. Establish current entry points

- [x] 2.1 Update `README.md` and `docs/README.md` to reach current specs and guides from the chat and Token Logger entry points. Check the installation, first-use, Core API, and capability links.
- [x] 2.2 Update `AGENTS.md` and `docs/agents/issue-tracker.md` to point reviewed behavior to OpenSpec and issue discussion and tracking to GitHub. Verify the agent and issue workflow still has a single discoverable entry point.
- [x] 2.3 Fold ongoing development, review, and documentation guidance into `CONTRIBUTING.md` and its focused guides. Account for overlap with the unmerged testing-guidance branch, and verify that the current local validation and release commands still resolve.

## 3. Reconcile current behavior and guides

- [x] 3.1 Reconcile the Core guides with the main specs and pinned source. Verify schema 19 and its migration entry, checkpoint continuation and full replay fallback, the public Core API boundary, and backup and recovery examples.
- [x] 3.2 Reconcile current chat, vision, and capability guidance with the merged tools and their route and platform gates. Check the source, signed release, and native evidence claims against their respective references and verify the first-use instructions.
- [x] 3.3 Consolidate live privacy and threat-model guidance in `SECURITY.md` and the focused guides. Verify the auth delta against Unix and Windows credential storage and run the available auth-store tests. Keep documented behavior, release evidence, and test coverage scoped to their platforms and revisions.
- [x] 3.4 During each guide rewrite, check any behavioral claim that lacks a main-spec requirement against source and tests. Capture confirmed requirements in the owning capability delta and validate the change before retiring the original prose.

## 4. Retire duplicates and preserve history

- [x] 4.1 Merge the unique material from paths marked **Merge** into the destination named in the design. Repair inbound links and anchors and verify that all unique procedures, caveats, and historical references remain reachable.
- [x] 4.2 Reindex historical records and relocate eligible bundles with their related reports and manifests. Verify that runner paths and tag-pinned release links still resolve and that raw evidence bytes are preserved.
- [x] 4.3 Resolve the duplicate ADR-0001 alias after preserving its issue links. Remove redundant copies only after checking their remaining consumers, and verify that each removal is accounted for by the inventory.

## 5. Verify the consolidated documentation

- [x] 5.1 Check the complete diff for broken links and anchors, current-versus-historical claim drift, and unintended edits to evidence. Verify the documentation-only scope with `git diff --check` and a file list.
- [x] 5.2 Run `openspec validate consolidate-repository-documentation --strict`, `openspec validate --specs --strict`, `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`, and `make check`.
