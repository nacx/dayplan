## Reviewer: architecture
## Scope checked
Round-2 diff 4a3dd7a..HEAD (ce7f259) in /Users/nacx/src/git-worktrees/dayplan-reminders. I read the full non-generated diff: internal/core/{reminders,planner,core}.go, connectapi/server.go, planner.proto plus the regenerated comments, ADR 0024, the new ui/src/lib/ticker.svelte.ts with today/minute, test/acceptance/harness/helpers.go, and the e2e fixtures/calendar helpers. I checked these against design.md, settled.md, implementation-notes.md (FX-1..5, PRAC-2), the brain's abstractions.md, and the notify adapter's re-watch loop. I relied on round-2 checks.md (lint/test/build/breaking all exit 0) and ran no builds myself.

## Findings
### ARCH-1 [minor] design.md still describes the old "drop and lose" behaviour for slow reminder watchers
- Where: /Users/nacx/src/dayplan/.factory/features/reminders/design.md:362, :513, :723
- Rule: Code mode check 7. The code should match design.md, and any deviation should be listed in implementation-notes.md.
- Evidence: FX-1 changed `fireDue` (internal/core/reminders.go:202-229). It now consumes only `min(free)` across watchers, waits `reminderDrain`, and leaves unsent reminders stored. design.md still says a full watcher "is dropped and its channel closed, like Subscribe" (line 362). The proto excerpt at line 513 says it "misses those reminders", and the risks section at line 723 says "the reminders consumed in that moment are lost for it". The deviation is listed in implementation-notes.md ("[fix round 1] FX-1"). The ADR 0024, core.go and proto comments were all updated consistently. Only the feature design doc is out of date, so this is bookkeeping, not an architectural problem.
- Fix: Update the three design.md passages to the new contract, or leave them and rely on the implementation-notes entry at learn time.

No other findings. Notes on what holds up:
- **Dependency direction and placement.** `reminderKick` is now created per scheduler run, nil'd on stop, and passed into `watchReminders`. It stays in core under `mu`. The ADR 0016 lifetime pattern is kept: there is no background work while nothing watches, and `kickReminders` is guarded by a nil check.
- **Consumption logic.** `fireDue` still consumes in one unrecorded `apply` under `mu`. The unguarded `ch <- d` cannot block, because `room` is at most the free slots of every remaining watcher and `mu` stops any other sender. `dropReminderWatcher` is idempotent, so the ctx-cancel goroutine racing a drop is safe.
- **Notify adapter.** It already re-watches when its channel closes (internal/adapter/notify/notify.go:79-95), so the new "watch again" contract needs no adapter change.
- **ADR consistency.** ADR 0024, the `Planner.WatchReminders` doc, the proto comment (a comment-only change, and `make breaking` passed) and the ABORTED message all agree.
- **`Ticker` extraction.** This is a justified extraction: two real instances, `Today` and `Minute`, shared the same code. It lives in ui/src/lib next to them, and the public API of both is unchanged.
- **Harness helpers.** `harness.All` and `Snapshot.Task` replace duplicated per-feature helpers in the shared acceptance harness, which is the right home. The e2e `chip`, `listRow`, `seedReminder` and `remindAt` helpers sit in the existing shared fixture modules.

## Learnings candidates
- abstractions.md lists `Today` (ui/src/lib/today.svelte.ts) but not the new `Ticker` base (ui/src/lib/ticker.svelte.ts) or `Minute`. Add `Ticker(samePeriod, msUntilNext)` as the reusable "reactive clock with a boundary timer plus a 30 s check", with Today and Minute as its instances.
- abstractions.md's acceptance-harness row should mention `harness.All(t, c)` (±30 days) and `Snapshot.Task(t, id)`, so future features don't add local `all`/`get` helpers again.
