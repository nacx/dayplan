## Reviewer: PRAC
## Scope checked
Diff 4a3dd7a..HEAD (round-1 fixes FX-1..FX-5): core reminder scheduler and fireDue in `internal/core/reminders.go` and `planner.go`, plus its tests; the docs in `core.go`, the proto, the generated code, ADR 0024 and the connectapi message; the notify adapter's resubscribe path, for context; the `Ticker`/`Today`/`Minute` extraction; ReminderPopover highlight-by-key; and the harness `All`/`Snapshot.Task` and the e2e `listRow`/`chip`/`seedReminder`/`remindAt` moves. Lint/test/build/breaking all pass per round-2/checks.md. I also ran `go test -race -count=5 -run 'TestScheduler|TestFireDue' ./internal/core/` and it passed, so the new burst test shows no flakiness.

The FX-1 fix holds. Nothing is consumed before it can be sent to every watcher, because the room is computed before the apply. When a single watcher is dropped, its reminders stay in the store. The notify adapter reads what is left in a closed channel and then watches again, so a burst is not lost. The per-run kick channel fixes PRAC-2 correctly: `kickReminders` now checks `reminderKick`, which is cleared together with `stopReminders`. The popover highlight (PRAC-3) is now correct: `active` always falls back to a valid index, and `choices` always has at least 3 entries, so `choices[active].key` is safe. `Ticker` keeps the behaviour of both `Today` and `Minute` the same as before.

## Findings
### PRAC-1 [minor] A watcher that is full at the start of a normal pass is dropped without the drain grace that the ADR describes
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders.go:196
- Rule: ADR 0024 (docs/adr/0024-reminders-and-notifications.md:54) says "a watcher still full after a short drain is dropped". Edge-case behaviour should match the documented contract.
- Evidence: `fireDue` drops any watcher with `free == 0` the moment it finds reminders due, whether or not a `reminderDrain` wait came before. Failure scenario:
  1. Exactly 64 late reminders are due at launch. The first pass sends all 64 (`left == false`), and the shell's buffer is now full.
  2. Within the next 100 ms another reminder comes due, or a restore from undo kicks the scheduler.
  3. The next pass drops the shell watcher straight away, with no grace period.
  - With one watcher, nothing is lost: the reminder stays stored, and notify logs a Warn and watches again after 100 ms of backoff.
  - With a second watcher, for example a Connect client, the dropped watcher misses that reminder even though it was reading normally.
  - The proto/core.go wording ("stays full while reminders wait") is looser and arguably matches the code, but the ADR wording does not.
- Fix: count a full watcher as `room = 0`: return `left = true` without consuming anything and go into the drain wait. Drop a watcher only when it is still full on the pass right after a drain, for example by tracking a `drained bool` passed in from `watchReminders`. Alternatively, reword the ADR to say a watcher that is full when reminders come due is dropped.

## Learnings candidates
- none
