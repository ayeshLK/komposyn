---
status: accepted
---

# Preserve exact-object and read-revision authority for file editing

This accepted ADR records the retained contract and the bounded negative
research disposition from issue #320. Any future edit must apply to the exact
mounted object and content revision from a host-recorded, previously approved
read in the same conversation; a model-supplied digest or pathname replacement
is not authority. The examined unprivileged candidates do not establish atomic
revision-bound effects, so no mechanism, editing profile, prototype, privileged
setup or model-facing capability is accepted. Editing remains unavailable.

The accepted [ADR-0010](0010-propose-approved-entry-replacement-for-file-editing.md)
supersedes only this ADR's requirement to modify the exact mounted object and
enforce the approved content revision at the effect point. The prior
approved-read authority, exact diff approval, protected-owner, scope,
lifecycle and independent evidence requirements remain. ADR-0010 selects no
concrete replacement mechanism and enables no capability.

Issue #320 closed on 2026-11-19 after PR #340 merged; its
[native dependency from #322](https://github.com/ayeshLK/komposyn/issues/322)
is resolved, but #322's positive-evidence and explicit enablement gate remains
unsatisfied. The [#320 design investigation](https://github.com/ayeshLK/komposyn/blob/72bcc60e55bae09a2925518393a85173be3063e5/docs/archive/harness/issue-320-editing-design.md)
records the contract, lease evidence, rejected candidates and missing evidence;
the [closeout](https://github.com/ayeshLK/komposyn/blob/72bcc60e55bae09a2925518393a85173be3063e5/docs/archive/harness/issue-320-closeout.md) records the bounded result
and provenance. This ADR does not close #267 or #315 and does not authorize
implementation or tool enablement.
