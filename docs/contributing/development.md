# Development guide

## Local setup

Install Go 1.26.11 or newer, clone the repository, and work from a feature
branch. This is the root module `github.com/ayeshLK/komposyn`.

## Specification workflow

Locate the capability in [OpenSpec main specs](../../openspec/specs/). Record
proposed behavior and its scenarios in a change under `openspec/changes/`.
Use `openspec status --change <name>` to check planning artifacts and
`openspec validate <name> --strict` to check the delta. Compare the
implementation and tests with the scenarios before archiving the reviewed
change. Keep the GitHub issue for discussion and tracking.

### Develop a harness feature

Use three PRs for features and changes to observable behavior in the
experimental `komposyn` harness. Use the normal PR workflow for refactors,
test maintenance, and prose corrections that preserve the existing contract.

1. **Approve the change spec.** Branch from `master` and start with the relevant
   [experimental chat capabilities](../../openspec/specs/experimental-chat/).
   Open a PR containing the proposal, design, affected capability deltas, and
   verification tasks under `openspec/changes/<name>/`. Describe success and
   failure scenarios, and call out any changes to provider routes, host
   authorization, data disclosure, persistence, or platform support. Link the
   tracking issue when one exists. Run
   `openspec validate <name> --type change --strict`. Merge the spec PR only
   after a reviewer approves its current revision and required checks pass.
   If the proposal is declined, close the PR unmerged. The review remains in
   GitHub and the proposal stays out of `master`.
2. **Implement the accepted change.** After the spec PR merges, start a fresh
   branch from `master`. Link the spec PR, implement the approved scope, and
   provide test or manual verification evidence for the scenarios. Check off
   tasks as you complete and verify them. If implementation requires a
   material change to approved behavior, get a revised change spec reviewed
   and merged before merging the implementation. Merge once reviewers confirm
   the implementation matches the approved change and required checks pass.
3. **Sync and archive the change.** After the implementation PR merges, branch
   from `master` and open a separate archive PR promptly. Link the spec and
   implementation PRs. Confirm the merged implementation satisfies the
   scenarios and the tasks are complete. Sync the deltas into the main specs,
   preserving existing requirements and scenarios outside the approved change.
   Move the change to the dated archive and run
   `openspec validate --specs --strict`. Review the resulting main specs and
   archive together before merging.

The accepted change stays active until the archive PR merges. During the gap
after implementation merges, read the main spec together with the active
delta and the merged implementation PR for the affected behavior. See the
[PR guide](pull-requests.md#harness-feature-prs) for what to link and show
at each stage.

For embargoed vulnerability fixes, follow the private disclosure and
coordinated release procedure in the [security policy](../../SECURITY.md).

## Useful commands

```sh
go test ./...
go test -race ./...
go vet ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...
make check
```

Focused library tests can be run while iterating:

```sh
go test ./plugins/token-logger -run TestName
```

The CI vulnerability check uses govulncheck v1.1.4 and fails for reachable
findings. Review any findings before release; do not silence them without a
recorded security rationale. `make check` runs formatting, module verification,
vet, and tests. Core CI also runs the public standalone CLI suite against the
candidate core with an isolated temporary module replacement and read-only
access. The normal CLI suite itself runs in the standalone repository.

## Release validation

Release Please owns the repository-wide module and experimental `komposyn`
version. Its workflow is manual-only; a merged release PR does not create a
tag. After review, manually dispatch Release Please from `master`, then
manually dispatch binary validation/signing/publication for that exact tag and
commit. Never create or move tags manually. See
[release verification](../release-verification.md),
[installation](../installation.md), and
[historical combined artifact verification](../historical-combined-releases.md).

## Final inspection

Before committing:

```sh
git diff --check
git status --short
git diff --stat
```

Review generated files and temporary artifacts. Do not commit local SQLite
files, WAL/SHM files, release archives, secrets, provider transcripts, or agent
metadata.
