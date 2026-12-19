## Reviewer: combined
## Scope checked
Spec pass first, from spec.md and the code only; design.md opened after the AC table was written. Read the full diff range 0001521e..334eb00. In core: reminders.go, next.go, planner.go `apply`, remote.go `ApplyRemote`, core.go. In syncclient: attempt.go, loop.go, client.go `pass`. Also connectapi `WatchNextReminder`, main.go wiring and shutdown order, store `SyncState`/connection model (lock order of `Paired`/`Attempt` under the core mutex), the ADR 0024/0031/0035/0037 and architecture.md edits, all acceptance tests, the hold/next/attempt unit tests and the history of the acceptance tests. Searched for every write path to `s.reminders`/`s.tasks` (only `apply` and `ApplyRemote` commit, and both call `notifyNext`), for stale "removed" wording, and for latest-value duplication (`pending.go`). Ran `go test -race -count=1 ./internal/core/ ./internal/adapter/syncclient/ ./test/acceptance/device-reminders/`: all pass. I left security and API review in depth to the specialists.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | consumption is an `apply` with remindersAfter=nil (reminders.go `fireDue`); `ApplyRemote` → `kickReminders` and `reminderOf` zero (remote.go:119, reminders.go:358) |
| AC-2 | met | moved instant read by `reminderOf` at the next wake; `ApplyRemote` kicks |
| AC-3 | met | as AC-1 (absent register → `reminderOf` zero) |
| AC-4 | met | `ApplyRemote` → `kickReminders` → `nextWake` re-arms |
| AC-5 | met | per-replica scheduler, no coordination |
| AC-6 | met | `fireDue` switch `!d.Late` → due at once |
| AC-7 | met | `hold` → `Paired`, `Attempt` (attempt.go:38), `held` map, wake goroutine on `done`; released → consumed via `apply` |
| AC-8 | met | `settleHeld` drops on `reminderOf` zero, logs "held reminder dropped" |
| AC-9 | met | `pass` defer → `attempts.finish` for any non-cancel outcome; `releaseAll` on unauthorized (loop.go) |
| AC-10 | met | `heldReminder.released` deadline `since+HoldMax`; `nextWake` sleeps to it |
| AC-11 | met | waiter `after = started`; `finish(n)` releases only `w.after < n` (attempt.go `wait`/`finish`) |
| AC-12 | met | any wake that finds ≥1 min late holds; no "since launch" state |
| AC-13 | met | fresh reminders bypass the hold in the same `fireDue` |
| AC-14 | met | `settleHeld` "moved" → normal scheduling at the new instant |
| AC-15 | met | `s.syncer == nil` or `!Paired` → delivered at once |
| AC-16 | met | `dropReminderWatcher` → `clear(s.held)`; reminder not consumed |
| AC-17 | met | `earliestReminder(false)` over `reminderOf` (live, not done) |
| AC-18 | met | zero time → `timeToProto` unset (server.go `WatchNextReminder`) |
| AC-19 | met | `notifyNext` after `kickReminders` in `apply` (planner.go:1063), which covers commands, undo/redo and consumption |
| AC-20 | met | `notifyNext` in `ApplyRemote` (remote.go:120) |
| AC-21 | met | buffer-1, drain-then-send under mu (next.go `notifyNext`); `Equal` check suppresses repeats |
| AC-22 | met | value is independent of the scheduler and the clock |
| Docs | met | WatchReminders and remind_at proto docs and ADR 0024/0031 wording corrected |
| Observability | met | "reminder held", "reminder hold released" reason synced/timed out, "held reminder dropped" reason; task IDs only |
| Edges (cancelled attempt at shutdown, clock back, done/deleted during hold) | met | `classCanceled` doesn't finish; `Stop` doesn't call `releaseAll`; `settleHeld` "no longer due" / zero |

No scope creep, and no non-goal was implemented. The deviations in implementation-notes (`nextWake`/`earliestReminder` instead of `nextUnheld`) don't change behavior and match ADR 0037's text.

Architecture: the `core.Syncer` port, the `UseSyncer` binding and the core logger are as designed and recorded in ADR 0037. architecture.md's seam table is updated, and no dependency rule is broken. Lock order holds: `Paired` and `Attempt` do one SQLite read and a non-blocking send under the core mutex, and nothing holds the single connection or store.mu while waiting on the core mutex. The design explicitly deferred the twin latest-value streams (next.go and pending.go), so I don't raise them.

### PRAC-1 [minor] The "hold released" log can carry an empty reason
- Where: internal/core/reminders.go, `fireDue` delivery loop (`s.log.Debug("reminder hold released", …, "reason", h.released(now))`)
- Rule: spec → Observability (release logged "with the reason: sync finished or timed out")
- Evidence: suppose a held reminder is still due but less than 1 minute overdue after a backward clock change (for example, held at T+5m and the clock is set back to T+30s). The `!d.Late` branch delivers it as fresh. `settleHeld` doesn't drop it, because it is not `at.After(now)`. The release line then logs `reason=""`. This is debug-only and the scenario is rare.
- Fix: log only when `released(now) != ""`, or log reason "fresh".

### TEST-1 [minor] The client's in-flight-pass exclusion (AC-11) is tested on the `attempts` struct, not through a real pass
- Where: internal/adapter/syncclient/attempt_test.go `TestAttemptsReleaseOnlyLaterPasses`
- Rule: checklist §3 Strength
- Evidence: the test drives `start`/`wait`/`finish` directly. No test calls `Attempt` while a real `pass` is in flight and then lets that pass *finish*, which would prove the wiring in `pass` (start at entry). `TestStopDoesNotReleaseAnAttempt` cancels the pass instead of finishing it. The acceptance test AC-11 covers it from the core side with the fake syncer, as the implementation notes say.
- Fix (optional): in a unit test, block the worker, call `Attempt` mid-pass, unblock it, and assert the channel stays open until the next pass finishes.

## Learnings candidates
- none

(Specialists this round: security, api. My verdict follows once their reports are provided.)
