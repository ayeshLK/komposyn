# Design

## Context

The [proposal](proposal.md) follows the consolidation merged in PR #376 at
`72bcc60e55bae09a2925518393a85173be3063e5`. The inventory covers the 113 paths
tracked under `docs/` at that revision.

## Goals / Non-Goals

- Give each implemented guarantee one owning OpenSpec capability. Keep a
  traceable mapping from removed behavioral claims to existing requirements or
  source- and test-backed deltas.
- Keep the steps a reader needs to operate, contribute to, or verify the
  software, with links to the applicable requirements.
- Changes to product behavior, Go APIs, migrations, installers, and release
  automation are outside the scope of this work.

## Decisions

### Put contracts in their existing capabilities

Sync and archive `consolidate-repository-documentation` first. Review changes
to the shared diagnostics capability against the resulting main spec so both
changes retain their scenarios. Use the
[project inspection delta](specs/token-logger/events-and-identity/spec.md) and
[diagnostics delta](specs/token-logger/diagnostics/spec.md) for the verified
gaps identified in exploration. Check the remaining affected guides for unique
behavior before deleting or shortening them. Use the implementation and tests
as evidence for any additional requirement. Keep examples, schema history,
compatibility evidence for a specific release, and operator instructions in
their reader-facing destinations.

### Keep findable history at the revision that contains it

Use [the consolidation merge revision](https://github.com/ayeshLK/komposyn/commit/72bcc60e55bae09a2925518393a85173be3063e5)
as the default pin for archived file content. Where a historical page depends
on an earlier revision for accuracy or linked context, use that revision and
verify the supporting links. Retain one short historical index with direct,
commit-pinned links or a pinned collection link that exposes the same records.
Use relative links for active local destinations and explicit commit SHAs for
retired historical copies. A release artifact reference stays tied to its
release or recorded revision.

Keep the eight published paths from the review on PR #376 and their existing
destinations reachable. The legacy editing-design path must still support
`#candidate-assessment` and take readers directly to the corresponding
section. Before retiring each other path, check current docs, OpenSpec
archives, workflows, scripts, and relevant issues or PRs. Preserve working
forwarding pages where published mutable-branch links need them. Keep raw
reports and manifests used by active reproduction instructions or record a
verified immutable replacement before moving any of them. Keep accepted ADRs
at their numbered paths and keep their historical wording.

### Keep procedures where readers look for them

The root README is the public entry point. CONTRIBUTING.md owns contributor
entry points and SECURITY.md owns the threat model and reporting policy.
AGENTS.md links to the agent workflow and reviewed capabilities. Retain focused
procedures whose real commands, scope limits, or examples would be hard to
find if embedded in capability scenarios. Keep Go signatures and field types
with package documentation and preserve compact behavioral examples in the
API guides.

## Risks / Trade-offs

- A recorded guarantee can disappear in a prose cleanup. Track each unique
  behavior through its spec or record evidence that the claim is obsolete.
- A historical permalink can lead to broken relative links on the pinned
  revision. Check key evidence chains end to end and use a better pin or
  retain the minimum local evidence where needed.
- Archive requirements are applied as whole requirement blocks. Compare the
  resulting main specs and existing scenarios to both changes before merging.

## File dispositions

**Pin** retires the working copy after reference checks and links to immutable
history. **Keep** retains an entry point, evidence, or procedure. **Trim**
retains the path and its unique guidance while replacing duplicated contract
text with links. **Forward** preserves a published path or anchor. **Retire**
carries forward any unique material before deleting the live page, subject to
the published-reference check.

| Baseline path | Disposition | Destination or reason |
| --- | --- | --- |
| `docs/README.md` | Keep | Main spec and guide index. |
| `docs/adr/0001-keep-lookup-root-for-chat-run.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0002-resolve-relative-read-paths-on-host.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0003-separate-working-directory-from-read-target-eligibility.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0004-relocate-token-logger-package.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0005-investigate-creation-broker-with-protected-authority-chain.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0006-proposed-negative-closeout-for-tested-file-creation-candidates.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0007-proposed-exact-revision-bound-file-editing-contract.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0008-propose-runtime-file-objects-and-approved-saves.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0009-startup-directory-creation-scope.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/adr/0010-propose-approved-entry-replacement-for-file-editing.md` | Keep | Numbered ADR with historical rationale and stable references. |
| `docs/agents/domain.md` | Keep | Glossary and ADR conventions used by agent instructions. |
| `docs/agents/issue-tracker.md` | Keep | Repository issue workflow linked from AGENTS.md. |
| `docs/agents/triage-labels.md` | Keep | Operational labels linked from AGENTS.md. |
| `docs/architecture.md` | Trim | Component boundary and data flow map. Link to capability specs for guarantees. |
| `docs/archive/README.md` | Trim | Preserve a discoverable index of immutable records and retained evidence. |
| `docs/archive/collector-append-checkpoint-design.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/collector-streaming-verification-design.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/composition-admission-sandbox-service.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/create-one-study.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/creation-integration-protocol.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/creation-isolation-design.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/creation-mechanism-proposal.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/editing-replacement-mechanism-proposal.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/evidence/issue-319-gate-a-startup-manifest.txt` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/evidence/issue-319-gate-a-startup-report.json` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/evidence/read-broker-composition-native-acceptance.json` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/file-lease-revision-binding-study.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/filesystem-enablement-policy.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/filesystem-enforcement-foundation.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/initial-sandbox-composition.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-164-acceptance.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-317-completion-tracking.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-318-search-completion.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-319-closeout.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-319-gate-a.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-320-closeout.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/issue-320-editing-design.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/issue-321-lifecycle-acceptance.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-321-owner-profile.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-322-metadata-profile-review.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/issue-322-replacement-mechanism-assessment.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/mutation-deferral.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/next-release-overview.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/openai-chatgpt-oauth-tool-protocol.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/phase-one-status.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-abnormal-lifecycle.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-approved-typed-read.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-composition-native-acceptance.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-feasibility.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/read-broker-native-actor.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-owner-integration.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/read-broker-owner-inventory.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/read-broker-owner-lifecycle.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-protected-alias-assessment.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-real-store-native-acceptance.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-tokenlogger-lifecycle.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-unregistered-read-implementation-plan.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/read-broker-unregistered-read-policy.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/recursive-listing-design.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/release-readiness-plan.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/release-validation.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/runtime-file-object-saves.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sandbox-design-proposal.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sandbox-feasibility-study.md` | Pin | Point the published forwarding page to the immutable archive copy. |
| `docs/archive/harness/search-files-design.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sqlite-named-vfs-prototype-report.json` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/sqlite-named-vfs-prototype.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sqlite-owner-aware-hook-contract.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sqlite-wal-shm-feasibility-report.json` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/sqlite-wal-shm-feasibility.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sqlite-writable-object-barrier-prototype.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/sqlite-writable-object-barrier-report.json` | Keep | Raw evidence with recorded provenance. Preserve the bytes and verify all paired record links. |
| `docs/archive/harness/sqlite-writable-vfs-options.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/harness/tool-use-phase-one-architecture.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/otel-alignment.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/archive/token-logger-package-relocation.md` | Pin | Retain access through the historical index and verify references before retiring the working copy. |
| `docs/codex-historical-recovery-v1.md` | Trim | Keep preview, apply, and history examples. Link contract details to token-logger/codex-recovery. |
| `docs/collector-performance-baseline.md` | Keep | Dated measurements and reproduction procedure. |
| `docs/contributing/development.md` | Keep | Build, validation, and specification workflow. |
| `docs/contributing/documentation-review.md` | Keep | Assigned recurring review procedure. |
| `docs/contributing/pull-requests.md` | Keep | Review and merge procedure. |
| `docs/contributing/testing.md` | Keep | Test commands and interpretation. |
| `docs/core-api.md` | Trim | Keep the public Go API entry points and package migration guidance. Link declarations and owning specs. |
| `docs/data-model.md` | Keep | Complete schema-19 table and column reference; link behavior to identity, storage, and pricing specs. |
| `docs/diagnostic-details.md` | Trim | Keep public API usage and evidence interpretation. Point privacy, paging, condition, and review guarantees to the diagnostics spec. |
| `docs/diagnostics-contract-v1.md` | Trim | Keep observer integration and coverage guidance. Link tested guarantees to the diagnostics spec. |
| `docs/harness/README.md` | Trim | Keep build, configuration, and terminal-use procedures. Link to experimental chat specs for behavior. |
| `docs/harness/capability-availability.md` | Trim | Keep release-specific availability and scoped evidence. Link current route, host, and approval rules to chat specs. |
| `docs/harness/demo/first-use.png` | Keep | Screenshot used by the trial and identified by the trial evidence. |
| `docs/harness/file-lease-revision-binding-study.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/first-use-evidence.md` | Keep | Scope and provenance for the public trial. |
| `docs/harness/first-use.md` | Keep | Runnable trial and expected user actions. |
| `docs/harness/issue-215-completion-tracking.md` | Keep | Preserve the published milestone and acceptance evidence path. |
| `docs/harness/issue-215-stage6-runner.md` | Keep | Active native evidence collection procedure. |
| `docs/harness/issue-320-closeout.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/issue-320-editing-design.md` | Forward | Preserve the published path and link to the pinned archived record. Preserve the published candidate-assessment anchor and its section link. |
| `docs/harness/issue-321-native-acceptance.md` | Keep | Native acceptance data and runner documentation. |
| `docs/harness/read-broker-feasibility.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/read-broker-manual-runner.md` | Keep | Active study runner procedure and published path. |
| `docs/harness/read-broker-owner-integration.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/read-broker-owner-inventory.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/release-validation.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/harness/sandbox-feasibility-study.md` | Forward | Preserve the published path and link to the pinned archived record. |
| `docs/historical-combined-releases.md` | Keep | Historical artifact and signer verification procedure. |
| `docs/installation.md` | Keep | Platform-specific installation, verification, and troubleshooting. |
| `docs/migration-backups.md` | Trim | Keep recovery steps, API examples, and backup handling. Link guarantees to the storage spec. |
| `docs/migrations.md` | Trim | Keep schema history and contributor workflow. Link upgrade guarantees to the storage spec. |
| `docs/pricing-catalog.md` | Keep | Catalog maintenance procedure and provenance. Link pricing behavior to the pricing spec. |
| `docs/project-inspection.md` | Trim | Keep request example and local interpretation guidance. Link cursor and privacy guarantees to events and identity. |
| `docs/release-verification.md` | Keep | Release workflow commands, signer verification, and recovery procedure. |
| `docs/standalone-compatibility-security.md` | Keep | Downstream coordination and security release procedure. |
| `docs/vision.md` | Trim | Keep project direction and rationale. Link current behavior to the specs. |
