# Review summary: recurring-tasks

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 0 | 6 | 14 | 8 fix items (eae4df3) | 6 | 2 | FIX |
| 2 | architecture, practices, security, consistency, ui, spec (full) | 0 | 3 | 4 | 2 fix items (b122034) | 1 | 3 | FIX |
| 3 | architecture, practices, consistency, spec (full) | 0 | 1 | 4 | 0 (design.md doc fixed by conductor) | 2 | 3 | DONE |
| 4 (after rebase onto main f0728f6: #41, #42 reminders, #43 statuses) | architecture, practices, api, ui, spec, test | 0 | 0 | 7 | 2 doc edits by conductor (78612bd) | 3 | 0 | DONE |

## Round 1 fixes
FX-1 UI no longer offers nesting a repeating task (mayNest pinned, store prediction guard, e2e) · FX-2 single `mayRepeat` predicate + `ruleOf` · FX-3 no occurrence past 9999-12-31 (`domain.LastDay`) · FX-4 open occurrence must belong to its series; subtask copies carry no series id · FX-5 generic acceptance helpers moved to the harness · FX-6 `--text-2xs`/`--text-xs` tokens · FX-7 number field shows only the digits it uses · FX-8 proto doc wording and wrapping.
## Round 2 fixes
FX-1 undo/redo that reactivates a series fails if a member is a subtask (member scan on reactivation) · FX-2 comment rewraps.

## Deferred
| ID | Severity | Item | Why / when |
|---|---|---|---|
| r1 CONS-2 / r2–r3 CONS-1 | minor / major (downgraded) | Private `wantCode`/`dayKey`/`get`/`wantLinks`, `link`/`setPriority` copies remain in subtasks, dependencies, priority acceptance packages | Settle when the reminders branch merges (`Snapshot.Get` vs `Snapshot.Task`); second-merging branch keeps one copy |
| r1 SPEC-1 | minor | Stale "Schedule / postpone … postpone_count" line in docs/architecture.md:96 | Predates the feature; docs follow-up |
| r1 UI-2 | minor | Repeat glyph SVG duplicated in RepeatPopover and TaskRow | Extract `RepeatGlyph` later |
| r1 UX-1 | minor | Out-of-range number disables Set with no inline hint | Polish follow-up |
| r1 UX-2 | minor | Vague stepper/number-field ARIA labels | With UX-1 |
| r3 ARCH-1/PRAC-1 | minor | `checkMembers` also scans on every first SetRecurrence (doc says otherwise) | Correct, µs cost; skip for never-used ids or add a member index later, and fix the doc comment |
(r1 SPEC-2 steppers: kept, recorded in settled.md.)

## Final checks (HEAD b122034)
make lint, make test (Go -race, vitest 718, all acceptance), make build, make breaking, make check: green. e2e (round 2): 231/232, only `reorder-perf.spec.ts @perf`, which fails on main ca09ddf the same way under load. Bench: complete-with-generation ~109µs, stop/undo ~62µs (budget 16ms). Real-app keyboard check passed (slice 9). Human step outstanding: click the ↻ label and the hover repeat button in the real app.

## Integration with main (slice I1)
Rebased onto f0728f6. Task.series_id 18 → 19 (reminders owns 18); migration 0005_recurrence.sql; repeat key Shift+R (hint ⇧ R; r = reminder, Shift+S = status); field 9 removed and reserved (reminders AC-25 rewritten, user decision); SetReminder/ClearReminder/SetPhase responses carry series; SetPhase(Done) generates like CompleteTask. Deferred r2–r3 CONS-1 resolved (8d1ef85: private helper copies removed).

## Round 4 deferred
| ID | Item |
|---|---|
| D-3 | ADR 0024 still says snoozed_until is deprecated and the column stays (ADR 0022 records the supersession); depends on a convention for editing committed ADRs |
| D-4 | No vitest/e2e that the status picker's Done adopts the generated occurrence into the undo step (works via the generic path today) |
| D-5 | No core/acceptance undo/redo test for SetPhase(Done) generation (same step machinery as AC-14) |

## Final checks (HEAD 78612bd, base origin/main f0728f6)
make lint, make test (vitest 880, Go, acceptance), make build, make breaking vs f0728f6, make check: green. e2e 286/287: only the reorder-perf @perf flake (fails on main the same way). Real-app keyboard check passed with Shift+R, r, Shift+S and x. Human step outstanding: clicking the ↻ label and hover repeat button in the real app.
