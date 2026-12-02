# Design

## Context

This baseline describes the experimental chat at `22aee36`. The [proposal](proposal.md) gives the motivation and the [delta spec](specs/approved-file-editing/spec.md) records the behavior future changes need to preserve.

## Goals

- Record which parts of the chat own an approved edit so reviewers can trace the contract across the provider, runtime, UI, and filesystem service.
- Keep the source baseline and the scope of native acceptance traceable to their evidence.

## Decisions

### Keep edit authority with the host

The provider proposes a text replacement using a retained read ID. The chat runtime owns the read receipt and derives the target and base from it. The terminal UI presents the exact target and diff for a once decision. The filesystem service checks the retained target and the current mutation scope before releasing the write. This division ties the filesystem effect to what the user reviewed even when the provider proposes the edit. See the [harness guide](../../../../docs/harness/README.md) and [runtime edit tests](../../../../internal/harness/runtime/rewrite_prototype_test.go).

### Use the implemented in-place behavior as the baseline

Directory-entry replacement was explored in [ADR-0010](../../../../docs/adr/0010-propose-approved-entry-replacement-for-file-editing.md). The merged implementation rewrites the retained file in place. Use the merged implementation and tests to establish the baseline, and use the ADR for the rationale and earlier alternatives. The [capability guide](../../../../docs/harness/capability-availability.md) records the merged edit behavior and its validation scope.

## Risks and trade-offs

- Another process can change the target name after the final check. The write still uses the retained file, and a detected name change is reported separately.
- Interruption after write release can leave partial or unknown content. The result communicates that uncertainty to the user.
- Native acceptance covered the documented Ubuntu/ext4 profile through normal chat dispatch with a scripted provider. Treat that evidence as scoped to the recorded profile and source revision. See the [edit closeout](https://github.com/ayeshLK/komposyn/issues/322#issuecomment-7243608157).
