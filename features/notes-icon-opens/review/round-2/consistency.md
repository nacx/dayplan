## Reviewer: consistency & duplication
## Scope checked
I reviewed the round 2 diff (9947ad3..HEAD): the TaskRow.svelte click handler, the TaskRow.test.ts case, the e2e fixtures move, and the new notes-glyph e2e test. I grepped for other copies of the `notesSaved` pattern and `/UpdateTask` response waits. I also read settled.md.

## Findings
No findings.
- The `notesSaved` helper was moved from two private copies, in notes.spec.ts and notes-glyph.spec.ts, into test/e2e/fixtures.ts. That removes the duplication.
- The other `/UpdateTask` waits (calendar-views.spec.ts:1043, rollover.spec.ts:42, edit.spec.ts:124) are single-shot waits or simple counters. They are only superficially similar, so I did not flag them.
- The new click branch in TaskRow.svelte reuses the existing `end("none")` and `end("notes")` paths and the `onexpand` callback. It adds no new abstraction.
- The new unit test and e2e test follow the neighbouring `glyphRow` and `glyph`/`disclosure` helper patterns.

## Learnings candidates
- none
