## Reviewer: SPEC (spec compliance)
## Scope checked
I read the spec, settled.md, implementation-notes.md and the round-4 checks. I then spot-checked the integration code in the worktree: the Shift+R key handlers, snooze remnants in docs and code, and the SetPhase(Done) path. I did not re-run the test suites, so the table below rests on the implementer's reported green runs in checks.md.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | Acceptance test green (notes, slice 3). Series id and the series row come from internal/core/series.go (SetRecurrence) and convert.go (seriesToProto). |
| AC-2 | met | `generate` in series.go, called from CompleteTask and DeleteTask. After the #43 merge, SetPhase(Done) also reaches it through internal/core/planner.go:404. |
| AC-3, AC-4, AC-5 | met | Series.Next, covered by TestSeriesNext and the oracle test. |
| AC-6 | met | Task.Occurrence plus the subtask copies in `generate`. |
| AC-7 | met | Outgoing links are copied inside `generate` (slice 5). |
| AC-8, AC-9, AC-10 | met | Only the open occurrence generates (`Open == t.ID` check in `generate`). Acceptance tests green. |
| AC-11 | met | Acceptance test green. |
| AC-12 | met | StopRecurrence returns only the removed series ids. |
| AC-13 | met | Rules are validated by protovalidate. Subtask and nesting guards are checkSeries and checkMembers. |
| AC-14 | met | seriesBefore/After steps plus keepOpen. |
| AC-15 | met | `New` loads series via LoadSeries. |
| AC-16 | met | `reserved 9` and `reserved "snoozed_until"`. `make breaking` is clean against origin/main f0728f6 (checks.md). |
| AC-17 | met | TestMigrationDropsSnooze opens at v4 and migration 0005 drops the column. |
| AC-18 to AC-24 | met | ui/src/lib/components/TaskList.svelte:861 and CalendarGrid.svelte:678 bind Shift+R (`case "R"` with the shift check). Titles read "Repeat (Shift+R)". e2e 286 passed, and the one failure is the known reorder-perf @perf flake. The real-app check passed. |

All ACs are met. Shift+R matches the spec wording, which was updated for the reminders integration. The integration deviations in implementation-notes.md are all covered by settled.md [integration] entries:
- series_id moved to 19.
- Migration is 0005.
- SetReminder, ClearReminder and SetPhase responses carry `series`.
- TestAC25 was rewritten.
- SetPhase(Done) generates.
- The hint is shown as ⇧ R.

I found no scope creep and no non-goals implemented. There is no postpone, schedule or `d` key.

## Findings
### SPEC-1 [minor] Stale "deprecated snoozed_until" comment in the adapter
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/adapter/connectapi/convert.go:133-134
- Rule: spec "Snooze removal" ("The core no longer has the field"; the API field is removed).
- Evidence: The comment says "The deprecated snoozed_until is never set". The field is now removed and reserved, so the comment is inaccurate. It has no behavioural effect.
- Fix: Delete that sentence.

### SPEC-2 [minor] ADR 0024 still says the snooze column stays and the field is deprecated
- Where: /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/docs/adr/0024-reminders-and-notifications.md:75-77
- Rule: spec "Docs no longer mention snooze".
- Evidence: ADR 0024 says "the column stays" and that Task.snoozed_until "is marked deprecated". That is now wrong. ADR 0022 records that it supersedes this, but 0024 has no pointer to 0022. The remaining "Snooze" mentions in docs/design.md and docs/architecture.md describe reminder re-notification, which is a different feature, so they are fine. architecture.md:120 deliberately notes the removal of the old day-level snooze.
- Fix: Add a one-line "superseded by ADR 0022" note to that bullet in ADR 0024, or leave it as an accepted historical record.

## Learnings candidates
- none
