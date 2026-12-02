# Design

## Context

The [proposal](proposal.md) pins the cleanup inventory to the merged OpenSpec baseline. The inventory below covers the 112 tracked paths under `docs/` at that revision, including raw acceptance reports and the public demo image.

## Goals

- Make current guidance easy to find from the four repository entry points and the documentation index.
- Keep each testable contract in its owning capability spec and give procedures and evidence stable references.
- Retire duplicate prose without losing unique information or working links.

## Decisions

### Give each document a job

| Destination | Information it owns |
|---|---|
| `openspec/specs/` | Normative current behavior and scenarios. Confirm each transferred guarantee against source and tests. The initial auth delta sharpens existing protections. Capture any other verified gap in its owning capability as it is found during the cleanup. |
| `README.md` and `docs/README.md` | Current reader entry points, quickstart, guide and spec navigation, and access to historical records. |
| `AGENTS.md` and `docs/agents/` | Repository scope, agent guardrails, and the GitHub issue workflow. Point behavioral requirements to OpenSpec. |
| `CONTRIBUTING.md` and `docs/contributing/` | Development, testing, review, and release responsibilities and entry points. |
| `SECURITY.md` | Threat model, data-handling implications, and vulnerability reporting. |
| Focused guides | Installer procedures, API examples, backups and recovery, pricing-catalog maintenance, and release verification. |
| ADRs and historical records | Accepted decisions, superseded approaches, versioned claims, reproduction evidence, and limitations. |

### Preserve the evidence trail

Inventory references in Markdown, scripts, workflows, testdata, and archived OpenSpec artifacts. Repoint current readers to current specs and guides. Move dated material into `docs/archive/` when its incoming and outgoing references can move with it. Keep script-facing paths and published evidence URLs stable when their consumers need the existing location or anchors. Use immutable Git or release links for retired copies where appropriate. Keep reports and manifests with their provenance and preserve their bytes.

Eight paths cited in the public evidence for issues [#215](https://github.com/ayeshLK/komposyn/issues/215), [#269](https://github.com/ayeshLK/komposyn/issues/269), and [#320](https://github.com/ayeshLK/komposyn/issues/320) keep short forwarding pages at their original paths. The editing design's forwarding page also preserves the published `#candidate-assessment` anchor and links directly to that section in the archive.

Keep existing ADR numbers and the canonical ADR-0001 path. The similarly named ADR-0001 alias is a removal candidate after its issue links are carried forward and known incoming references are accounted for. The local `docs/testing-contract-guidance` branch contains unmerged edits to shared guides, so compare overlapping guidance and keep its unpublished decisions distinct when applying this plan.

### Reconcile current claims with source

The first corrections are schema 19 in the migration guide, verified checkpoint continuation in the architecture guide, and conditional editing in current chat and vision guidance. Where a historical source describes a different release, retain the original claim with its revision and date. Check live publication status only where a guide makes a release availability claim. The signed release and native evidence remain scoped to their recorded artifacts and profiles.

## File dispositions

**Keep** retains the path and purpose. **Keep and refresh** updates current claims and links. **Merge** moves unique live material to the named home and retires the redundant prose after repairing references. **Archive** keeps identifiable historical material, with relocation subject to its consumers. **Archive and forward** moves the record while preserving its published path. **Remove candidate** marks a redundant copy whose remaining references must be accounted for before deletion.

### Top-level documentation

| Path | Disposition | Destination or reason |
|---|---|---|
| `docs/README.md` | Keep and refresh | Active guide and spec index with a clearly labeled historical index. |
| `docs/architecture.md` | Keep and refresh | One component and data-flow map. Link implementation guarantees to their specs. |
| `docs/codex-historical-recovery-v1.md` | Keep and refresh | Core API workflow and history examples. Link eligibility and outcomes to token-logger/codex-recovery. |
| `docs/collector-append-checkpoint-design.md` | Archive | Keep #139 rationale and measurements. Point current readers to ingestion and the performance baseline. |
| `docs/collector-performance-baseline.md` | Keep | Keep reproducible measurements and date the results in the maintainer index. |
| `docs/collector-streaming-verification-design.md` | Archive | Preserve implementation and performance evidence. Reference it from ingestion maintainer guidance where needed. |
| `docs/core-api.md` | Keep and refresh | Canonical supported Go integration guide. Link contracts to the capability specs and keep the downstream boundary. |
| `docs/data-model.md` | Keep and refresh | Retain SQLite layout and provenance reference. Replace duplicated behavioral descriptions with spec links. |
| `docs/devrel-content-plan.md` | Merge | Move the recurring review procedure to contributing/documentation-review.md. Retain rollout history via a pinned reference. |
| `docs/diagnostic-details.md` | Keep and refresh | Keep the local inspection, review, and paging API reference alongside the diagnostics spec. |
| `docs/diagnostics-contract-v1.md` | Keep and refresh | Keep the public typed failure and mailbox reference. Link behavioral rules to token-logger/diagnostics. |
| `docs/diagnostics-instrumentation.md` | Merge | Keep the supported surface and any unique public coverage in diagnostics-contract-v1.md and diagnostic-details.md. Preserve dated implementation measurements by reference. |
| `docs/historical-combined-releases.md` | Keep | Stable verifier instructions for v0.7.0 and earlier signed artifacts. |
| `docs/installation.md` | Keep and refresh | Canonical signed install, upgrade, verification, and uninstall procedure. |
| `docs/migration-backups.md` | Keep and refresh | Keep the backup and restore procedure. Link compatibility and refusal behavior to the storage spec. |
| `docs/migrations.md` | Keep and refresh | Synchronize the migration history through schema 19 and keep the procedure for adding a migration. |
| `docs/otel-alignment.md` | Archive | Retain the alignment audit and its interoperability limits as a dated reference. |
| `docs/pricing-catalog.md` | Keep and refresh | Retain catalog maintenance, provenance, and rate review; link report behavior to the pricing spec. |
| `docs/privacy.md` | Merge | Move live data inventory and nested guide links into SECURITY.md and the Core API reference. Preserve disclosure caveats. |
| `docs/project-inspection.md` | Keep and refresh | Keep versioned request/response examples and verify schema-specific notes against current source. |
| `docs/release-verification.md` | Keep and refresh | Canonical maintainer guide for manual publication, signer verification, and resume procedure. |
| `docs/security-model.md` | Merge | Fold the live threat model and disclosure checklist into SECURITY.md, retaining precise guides for deeper operational steps. |
| `docs/standalone-compatibility-security.md` | Keep and refresh | Preserve cross-repository compatibility review and private security release procedures. |
| `docs/token-logger-package-relocation.md` | Archive | Retain transition evidence with ADR-0004. Keep supported import guidance in core-api.md. |
| `docs/vision.md` | Keep and refresh | Keep product direction. Link the current capability map instead of maintaining a second shipped-feature inventory. |

### Decisions

| Path | Disposition | Destination or reason |
|---|---|---|
| `docs/adr/0001-keep-lookup-root-for-chat-run.md` | Keep | Canonical ADR-0001 and existing decision history. |
| `docs/adr/0001-keep-working-directory-for-chat-run.md` | Remove candidate | This is an alias to canonical ADR-0001. Carry over its issue pointers and retain a redirect if needed for inbound URLs. |
| `docs/adr/0002-resolve-relative-read-paths-on-host.md` | Keep | Accepted decision on relative-path resolution. |
| `docs/adr/0003-separate-working-directory-from-read-target-eligibility.md` | Keep | Accepted decision and scoped native evidence for outside-directory reads. |
| `docs/adr/0004-relocate-token-logger-package.md` | Keep | Package path decision and downstream compatibility context. |
| `docs/adr/0005-investigate-creation-broker-with-protected-authority-chain.md` | Keep | Accepted investigation and trust-boundary rationale. |
| `docs/adr/0006-proposed-negative-closeout-for-tested-file-creation-candidates.md` | Keep | Accepted negative result for the tested candidates. |
| `docs/adr/0007-proposed-exact-revision-bound-file-editing-contract.md` | Keep | Earlier accepted editing boundary. Retain the decision chain to ADR-0010. |
| `docs/adr/0008-propose-runtime-file-objects-and-approved-saves.md` | Keep | Maintain the accepted concurrency and save-approval rationale. |
| `docs/adr/0009-startup-directory-creation-scope.md` | Keep | Canonical fixed startup-scope decision. |
| `docs/adr/0010-propose-approved-entry-replacement-for-file-editing.md` | Keep | Preserve the historical replacement direction and scoped in-place outcome. Link actual behavior to approved-file-editing. |

### Agent and contributor guides

| Path | Disposition | Destination or reason |
|---|---|---|
| `docs/agents/domain.md` | Keep | Domain discovery and ADR workflow. Reference from AGENTS.md. |
| `docs/agents/issue-tracker.md` | Keep and refresh | GitHub owns discussion and tracking. Link reviewed behavioral requirements to OpenSpec. |
| `docs/agents/triage-labels.md` | Keep | Shared issue label definitions used by contributor tooling. |
| `docs/contributing/development.md` | Keep and refresh | Local development commands and links to the spec workflow and canonical release procedure. |
| `docs/contributing/documentation-review.md` | Keep and refresh | Canonical documentation review procedure, absorbing durable cadence guidance from devrel-content-plan.md. |
| `docs/contributing/pull-requests.md` | Keep and refresh | Evidence and handoff guidance, including applicable spec validation and traceability. |
| `docs/contributing/testing.md` | Keep | Existing testing entry point. Check overlap with local branch docs/testing-contract-guidance before changing shared guidance. |

### Experimental chat documentation

| Path | Disposition | Destination or reason |
|---|---|---|
| `docs/harness/README.md` | Keep and refresh | Current terminal controls and configuration guide. Link to the specs and the historical evidence index. |
| `docs/harness/capability-availability.md` | Keep and refresh | Retain a compact route and platform matrix and label source, binary, and evidence claims. |
| `docs/harness/composition-admission-sandbox-service.md` | Archive | Preserve architecture rationale and reviewed composition boundaries for maintainers. |
| `docs/harness/create-one-study.md` | Archive | Retain the #319 candidate mechanism and measured feasibility record. |
| `docs/harness/creation-integration-protocol.md` | Archive | Preserve #321 composition rationale and historical validation. Refer current contract to approved-file-creation. |
| `docs/harness/creation-isolation-design.md` | Archive | Retain #319 trust-boundary alternatives and selected candidate rationale. |
| `docs/harness/creation-mechanism-proposal.md` | Archive | Keep the pre-#359 candidate and decision trail. |
| `docs/harness/demo/first-use.png` | Keep | Retain the versioned staged illustration used by README.md and first-use-evidence.md. |
| `docs/harness/editing-replacement-mechanism-proposal.md` | Archive | Preserve the alternative considered for #322 and link the implemented path separately. |
| `docs/harness/evidence/issue-319-gate-a-startup-manifest.txt` | Archive | Keep exact evidence bytes with the Gate A report and parent record. |
| `docs/harness/evidence/issue-319-gate-a-startup-report.json` | Archive | Keep the raw Gate A evidence at a stable path with its manifest. |
| `docs/harness/evidence/read-broker-composition-native-acceptance.json` | Archive | Keep the raw #243 composition evidence used by its acceptance record. |
| `docs/harness/file-lease-revision-binding-study.md` | Archive and forward | Retain #320 measurements and reproduction scope. |
| `docs/harness/filesystem-enablement-policy.md` | Archive | Keep the historical policy transition. Link current behavior to the filesystem specs. |
| `docs/harness/filesystem-enforcement-foundation.md` | Archive | Retain the earlier enforcement contract and progression evidence. |
| `docs/harness/first-use-evidence.md` | Keep | Retain the evidence and scoped claims supporting the current public walkthrough. |
| `docs/harness/first-use.md` | Keep and refresh | Canonical first-use workflow and synthetic file-disclosure instructions. |
| `docs/harness/initial-sandbox-composition.md` | Archive | Keep the early trust and coverage audit. |
| `docs/harness/issue-164-acceptance.md` | Archive | Retain process, auth, and UI milestone acceptance without treating it as the current test matrix. |
| `docs/harness/issue-215-completion-tracking.md` | Archive | Preserve #215 evidence and acceptance contract at its linked path. |
| `docs/harness/issue-215-stage6-runner.md` | Keep | Keep the reproduction procedure and links to revision-specific outputs. |
| `docs/harness/issue-317-completion-tracking.md` | Archive | Preserve listing acceptance and profile enablement evidence. |
| `docs/harness/issue-318-search-completion.md` | Archive | Preserve search acceptance and ext4 enablement evidence. |
| `docs/harness/issue-319-closeout.md` | Archive | Keep the accepted negative and positive findings scoped to the tested mechanisms. |
| `docs/harness/issue-319-gate-a.md` | Archive | Keep the Gate A disposition and links to the original evidence pair. |
| `docs/harness/issue-320-closeout.md` | Archive and forward | Keep the bounded negative result and its evidence chain. |
| `docs/harness/issue-320-editing-design.md` | Archive and forward | Retain initial alternatives and test conditions with its closeout. |
| `docs/harness/issue-321-lifecycle-acceptance.md` | Archive | Preserve the composed creation lifecycle evidence and its limits. |
| `docs/harness/issue-321-native-acceptance.md` | Keep | Keep the active runner-facing evidence reference and reproduction anchors. |
| `docs/harness/issue-321-owner-profile.md` | Archive | Preserve owner-profile foundation decisions and their delivery boundary. |
| `docs/harness/issue-322-metadata-profile-review.md` | Archive | Preserve the measured metadata profile and choice rationale. |
| `docs/harness/issue-322-replacement-mechanism-assessment.md` | Archive | Retain the reviewed mechanism comparison and evidence basis. |
| `docs/harness/mutation-deferral.md` | Archive | Mark as a historical scheduling record. Route current capability links to the specs and matrix. |
| `docs/harness/next-release-overview.md` | Archive | Retain the v0.14.0 overview as release history and preserve the existing tag-pinned changelog URL. |
| `docs/harness/openai-chatgpt-oauth-tool-protocol.md` | Archive | Preserve provider protocol rationale, fixture evidence, and the dated live verification behind the route. |
| `docs/harness/phase-one-architecture.md` | Merge | Move durable current component boundaries into docs/architecture.md and keep the original milestone via a pinned reference. |
| `docs/harness/phase-one-security.md` | Merge | Move the live chat disclosure and persistence guidance to SECURITY.md and the relevant specs. Retain historical context by reference. |
| `docs/harness/phase-one-status.md` | Archive | Keep the dated acceptance matrix and its unfinished or untested cases. |
| `docs/harness/phase-two-auth-boundary.md` | Merge | Keep verified runtime and provider boundaries in the auth spec and operational guidance in the harness guide and SECURITY.md. |
| `docs/harness/read-broker-abnormal-lifecycle.md` | Archive | Retain lifecycle evidence with worker cleanup and refusal limits. |
| `docs/harness/read-broker-approved-typed-read.md` | Archive | Preserve the accepted typed-read rationale and fixture evidence. Link current behavior to filesystem-disclosure. |
| `docs/harness/read-broker-composition-native-acceptance.md` | Archive | Preserve #243 acceptance with its exact revision, limits, and JSON evidence. |
| `docs/harness/read-broker-feasibility.md` | Archive and forward | Retain the study profile, evidence and ownership rationale. |
| `docs/harness/read-broker-manual-runner.md` | Keep | Keep the live reproduction steps and prerequisites for the study runner. |
| `docs/harness/read-broker-native-actor.md` | Archive | Retain the actor matrix and evidence format used by historical study comparisons. |
| `docs/harness/read-broker-owner-integration.md` | Archive and forward | Preserve the reviewed integration rationale and coverage gaps at its revision. |
| `docs/harness/read-broker-owner-inventory.md` | Archive and forward | Retain the source and runtime inventory with its unverified lifecycle areas. |
| `docs/harness/read-broker-owner-lifecycle.md` | Archive | Retain native lifecycle outcomes and context. |
| `docs/harness/read-broker-protected-alias-assessment.md` | Archive | Retain policy and evidence history for eligibility decisions. |
| `docs/harness/read-broker-real-store-native-acceptance.md` | Archive | Keep scoped real-store and outside-directory evidence intact. |
| `docs/harness/read-broker-tokenlogger-lifecycle.md` | Archive | Preserve the Token Logger integration feasibility and ownership decision trail. |
| `docs/harness/read-broker-unregistered-read-implementation-plan.md` | Archive | Retain the historical work plan with its policy and acceptance links. |
| `docs/harness/read-broker-unregistered-read-policy.md` | Archive | Preserve policy options and selection history linked to ADR-0003. |
| `docs/harness/recursive-listing-design.md` | Archive | Retain design rationale and link active listing behavior to filesystem-disclosure. |
| `docs/harness/release-readiness-plan.md` | Archive | Index with the v0.14.0 release bundle. Put recurring release steps in release-verification.md. |
| `docs/harness/release-validation.md` | Archive and forward | Preserve the versioned publication evidence and pending live checks at a stable reference. |
| `docs/harness/runtime-file-object-saves.md` | Archive | Retain accepted save/concurrency rationale with ADR-0008 and point to the current specs. |
| `docs/harness/sandbox-design-proposal.md` | Archive | Keep the historical direction and evidence gates for the scoped feasibility work. |
| `docs/harness/sandbox-feasibility-study.md` | Archive and forward | Keep reproduction commands with their historical profiles and interpretation. |
| `docs/harness/search-files-design.md` | Archive | Keep literal search design rationale and link the current contract to filesystem-disclosure. |
| `docs/harness/sqlite-named-vfs-prototype-report.json` | Archive | Preserve the measured report alongside its producer documentation. |
| `docs/harness/sqlite-named-vfs-prototype.md` | Archive | Keep the prototype and interpretation paired with its report. |
| `docs/harness/sqlite-owner-aware-hook-contract.md` | Archive | Retain decision rationale and pinned integration assessment. |
| `docs/harness/sqlite-wal-shm-feasibility-report.json` | Archive | Preserve the measured report alongside its producer documentation. |
| `docs/harness/sqlite-wal-shm-feasibility.md` | Archive | Keep the feasibility findings and reproduction context with the report. |
| `docs/harness/sqlite-writable-object-barrier-prototype.md` | Archive | Keep the prototype rationale and bounded measurements with the report. |
| `docs/harness/sqlite-writable-object-barrier-report.json` | Archive | Preserve the raw report alongside its producer documentation. |
| `docs/harness/sqlite-writable-vfs-options.md` | Archive | Retain the writable VFS comparison and decision context. |
| `docs/harness/tool-use-phase-one-architecture.md` | Archive | Preserve #198 rationale and link implemented authorization and tool behavior to conversation-tools. |

## Risks and trade-offs

- Some older links leave the repository through released artifacts, issues, and test instructions. Treat a missing in-repository reference as one input and preserve a stable source reference when evidence still has readers.
- Specs describe implementation guarantees. Keep speculative mechanisms and dated policy in historical records so they remain available without acquiring the status of a shipped requirement.
- Copying a full guide into a root document would make the entry point harder to scan. Preserve detailed steps in focused guides and use the root files to establish ownership and navigation.
