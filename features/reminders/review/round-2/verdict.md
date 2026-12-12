# Round 2 verdict: DONE
All checks pass: lint, test, build and breaking, and e2e is 250/251. The only e2e failure is the known unrelated `@perf` reorder timing flake, which passed when run alone. Reviewers confirm all five round-1 fixes and the deferred PRAC-2 kick-per-run fix. No reviewer raised a blocking or major finding. I checked the one finding about behaviour (PRAC-1) in `internal/core/reminders.go:194-201`. It is real but minor: the only production watcher, the shell, loses nothing. Another round for it would be churn.

The human real-app checks (AC-21/22/23 and the SPEC-1 checklist from round 1) are still pending by design. They must be done and recorded before merge. They are not a code item.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | A watcher that is already full when a pass starts is dropped without the drain grace ADR 0024:54 describes | Verified. `fireDue` drops any watcher with `free == 0` at once. The time it drops early is when another reminder comes due within about 100 ms of an exact 64-reminder burst. The sole watcher (notify) loses nothing: the reminder stays stored, notify reads what is left in its channel and watches again. Only a second, simultaneous watcher could miss a reminder, and no such client exists. For the final report, pick one of two fixes: (a) reword ADR 0024:54 to "a watcher still full when reminders come due is dropped", which is a doc-only change, or (b) treat a full watcher as having no room, enter the drain wait, and drop it only if it is still full after the drain. |
| SPEC-1 (r2) | minor | With several watchers, delivery is narrower than "delivered once to every client" | At-most-once holds, the sole-watcher case never misses a reminder, and ADR 0024 and the proto document the behaviour. The same root cause as PRAC-1. |
| CONS-1 | minor | `dependencies/helpers_test.go:119` keeps its own `all()` | Round 1 explicitly allowed this. The package predates the feature and uses its own snapshot type, so it only partly matches `harness.All`. |
| TEST-1 | minor | `ticker.svelte.ts` has no test of its own | The unchanged `today.test.ts` and `minute.test.ts` fully cover its behaviour through its only two instances. |
| TEST-2 | minor | The burst test paces reads with a real 1 ms sleep against the real 100 ms `reminderDrain` | Reviewers ran it 5x and 3x under `-race` with no failures. Make the drain injectable if it ever flakes. |
| ARCH-3, UX-1, UX-2, UX-3, UI-1, UI-2, CONS-3 (r1) | minor | Carried over from the round-1 deferrals | The reasons are unchanged; see round-1/verdict.md. |
| SPEC-1 (r1) | minor | The human real-app checklist has no recorded results | A human step. Required before merge. |

## Rejected
| ID | Reason |
|---|---|
| ARCH-1 | Already resolved. design.md:360-364 and :725 now describe consume-to-fit and drop-after-drain. The caller updated all three passages after the architecture report. |

## Re-review scope for next round
None. The verdict is DONE.

## Learnings candidates
- **Bounded streams that consume before sending (from round 1, now validated):** consume only `min(free)` across watchers, wait for a drain, and leave the rest stored. Drop a watcher only when it is still full after a grace period, and state that rule the same way in the ADR, the proto and the code comments. PRAC-1 shows how the wording drifts. This belongs in the Go stack review checklist next to the Subscribe drop rule.
- **abstractions.md additions:**
  - `Ticker(samePeriod, msUntilNext)` in `ui/src/lib/ticker.svelte.ts`: a reactive clock with a boundary timer plus a 30 s check. `Today` and `Minute` are its instances.
  - `harness.All(t, c)` (±30 days) and `Snapshot.Task(t, id)` in `test/acceptance/harness/helpers.go`, so features stop adding their own `all` and `get`.
  - The e2e helpers `listRow`/`chip` (`test/e2e/calendar.ts`) and `seedReminder`/`remindAt` (`test/e2e/fixtures.ts`).
  - The round-1 stale-brain list: notify in architecture.md, `testutil`, `ShellBridge`, `waitFor`, `ReminderPopover`, `MiniCalendar`, `time.ts`.
- **The round-1 candidates still stand:**
  - Reuse analysis across languages (the TS twin of a Go extraction).
  - Define e2e helpers shared within one feature in `fixtures.ts`/`calendar.ts` from the start.
  - After merging main, grep for parallel-branch acceptance helpers.
  - INVALID_ARGUMENT for checks against the server clock.
  - The missing sub-13px font token.

Relevant files:
- /Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders.go (fireDue, around :180-230)
- /Users/nacx/src/git-worktrees/dayplan-reminders/docs/adr/0024-reminders-and-notifications.md (:54, the wording behind PRAC-1)
- /Users/nacx/src/dayplan/.factory/features/reminders/review/round-2/
