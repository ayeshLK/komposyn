# Manual documentation review

Review documentation every fourteen days. **ayeshLK** is the default
accountable owner and may name a delegate for an individual review. Release
and change authors update affected documentation whenever user-facing behavior
changes; do not wait for the next review. This manual process schedules no
automated reminders.

Start with the assigned [cycle 1 review #307](https://github.com/ayeshLK/komposyn/issues/307).
Use that issue to record findings and schedule the next review when the work
is complete.

## Completing a review and continuing the cadence

Record the actual checks and gaps in the assigned issue before checking boxes
or dating material. If the review is overdue, record the original due date,
actual completion date, and reason.

Use the template below for the next cycle. Carry forward the publication
reference and link the review you just completed. Calculate the next due date
from the actual completion date, replacing the placeholder with the recorded
UTC date.

```sh
REVIEW_DATE='YYYY-MM-DD'
DUE_DATE=$(python3 -c 'import datetime,sys; print(datetime.date.fromisoformat(sys.argv[1]) + datetime.timedelta(days=14))' "$REVIEW_DATE")
printf 'Next review due: %s\n' "$DUE_DATE"
```

Check for an existing issue for the next cycle. Copy the template to
`/tmp/komposyn-documentation-review.md`, fill the schedule and scope fields,
and review it for private information.
If an issue already exists, update its schedule and assignment while
preserving any review evidence. Otherwise, create it with the concrete due date
and named reviewer.

```sh
REVIEW_OWNER=ayeshLK
gh issue create --repo ayeshLK/komposyn \
  --title "Documentation review due $DUE_DATE" \
  --assignee "$REVIEW_OWNER" \
  --body-file /tmp/komposyn-documentation-review.md
```

Verify the next issue's assignment and due date. Record the outcome and link
the next assigned issue before closing the completed review.

## Reusable review issue body

Copy the following body. Replace `PENDING` scheduling fields before filing;
review findings remain pending until actually checked. A checked box must link
to its result or explain the scoped check, not imply that every provider or
platform passed.

```markdown
Part of https://github.com/ayeshLK/komposyn/issues/301.
Review setup: https://github.com/ayeshLK/komposyn/issues/305.

## Schedule and scope

- Cycle: PENDING
- Accountable owner / assigned reviewer: ayeshLK (or named delegate)
- Created on (UTC date): PENDING
- Original due date (UTC): PENDING
- Status: PENDING (scheduled / overdue, with reason and actual dates)
- Publication timestamp (UTC), revision, and URL: PENDING
- Previous review issue and completion date: PENDING
- Reviewer and actual review date (UTC): PENDING until performed
- Release/binary version and source commit checked: PENDING
- Environment: PENDING (OS, architecture, terminal, native/fixture context)
- Provider, model, and authentication route checked: PENDING (no secrets)

## Checks

- [ ] README explains audience, experimental status, current value, and one
      starting action; Token Logger library and production komposyn-lg remain
      discoverable. Compare released, source-only, and proposed claims.
- [ ] Follow the public journey through installation, quickstart, and the
      guided trial: provider selection, text, plan, and tool approval. Record
      exact commands/actions and outcomes; optional Linux reads require the
      documented trusted backend and synthetic exact-file approval.
- [ ] Check provider/auth/platform claims against scoped evidence; record
      unsupported or unverified combinations without implying compatibility.
- [ ] Verify prerequisites, installer examples, release references, and links.
- [ ] Check demo freshness, version/platform/auth labels, synthetic content,
      and equivalent text walkthrough. Keep staged illustrations separate
      from live-provider or native-platform validation.
- [ ] Review roadmap wording and resolved limits against actual behavior.
- [ ] Check GitHub description/topics and ordinary contribution/feedback
      routes; keep private security reporting distinct.
- [ ] Review voluntary new-user feedback and recurring questions. In cycles
      1 and 2, explicitly record whether volunteers understood the project,
      completed the trial, and found contribution/feedback routes. Record
      concrete follow-ups; no telemetry and no adoption inference from silence.
- [ ] Add last-verified dates only for material actually checked, scoped to
      those checks; leave pending evidence pending.
- [ ] Record outcomes, gaps, follow-ups, and an assigned next review below.

## Evidence and outcomes

For each check record: material/link; exact check actually performed; evidence
kind (text review / fixture / live provider / native platform); checked date;
release/commit; environment and auth route; observed outcome; gaps; follow-up
issue/owner. Redact credentials, prompts, responses, private paths, and account
identifiers. Use private security reporting for sensitive findings.

PENDING — no review checks have been performed by creating this issue.

Voluntary feedback (required explicitly for cycles 1 and 2): PENDING.
Record “no voluntary feedback received” when applicable, not successful
onboarding or adoption. Link sanitized reports and actionable follow-ups.

## Completion and next review

- Actual completion date (UTC): PENDING
- Outcome and unresolved gaps / follow-up issues with owners: PENDING
- Next owner: ayeshLK (or named delegate)
- Next due date (actual review completion date + 14 days, UTC): PENDING
- Next assigned review issue URL: PENDING

Before closing, create or roll forward the next assigned review with that
concrete due date and link it here. Preserve the original due date and overdue
history. This is a manual process with no automated reminders. Update affected
documentation when behavior changes, including between reviews.
```

## First-cycle record

The public documentation rollout [PR #306](https://github.com/ayeshLK/komposyn/pull/306)
merged on 2026-11-13 at 05:55:30 UTC. The
[publication commit](https://github.com/ayeshLK/komposyn/commit/a2db268c07f945c27e7fab504df4fdd266edbde0)
started the fourteen-day window, with a first due date of 2026-11-27 UTC.
The [metadata rollout #304](https://github.com/ayeshLK/komposyn/issues/304)
and [review setup #305](https://github.com/ayeshLK/komposyn/issues/305)
are closed. Setup evidence and the assigned issue are recorded in
[#305's closeout](https://github.com/ayeshLK/komposyn/issues/305#issuecomment-6845716927).
