## Reviewer: PRAC (correctness & best practices)
## Scope checked
I reviewed `ca09ddf..HEAD` in /Users/nacx/src/git-worktrees/dayplan-reminders against settled.md, design.md and ADR 0024. Areas read:
- Core: reminders.go, wait.go, undo.go, planner.go apply/New, links.go relations, pending.go.
- Domain: reminder.go.
- Store: sqlite/store.go and migration 0004.
- Adapters: notify/notify.go, connectapi/server.go and convert.go, main.go (shell bridge and notifier).
- UI: time.ts, shell.ts, minute.svelte.ts, tasks.svelte.ts, view.svelte.ts, day.ts, App.svelte, TaskList.svelte, CalendarGrid.svelte, TaskRow.svelte, ReminderPopover.svelte, MiniCalendar.svelte.

Commands: `go vet ./internal/...` is clean. I did not re-run `make lint`, `make test`, `make build` or `make breaking`. All four exit 0 at HEAD 4a3dd7a in round-1/checks.md.

## Findings
### PRAC-1 [major] More than 64 reminders due at once are consumed but never delivered
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders.go:186-206 (`fireDue`); `reminderBuffer = 64` at :95
- Rule: settled [spec] "Reminders that came due while the app was quit are delivered on the next launch, one notification per task". ADR 0024:53 says a watcher that falls behind "is dropped … and watches again", which implies nothing is lost.
- Evidence: `fireDue` deletes every due reminder in one `apply`, under `mu`, before sending any of them. It then does non-blocking sends to each watcher and drops a watcher whose 64-slot buffer is full. Failure case:
  - The user quits for a holiday with 70 or more reminders set and relaunches.
  - The first scheduler pass consumes all 70 at once.
  - `notify.Run` is the only watcher. It drains slowly (one macOS `Send` per item), so roughly the 65th send finds the buffer full and the watcher is dropped. Because it was the last watcher, the scheduler stops too.
  - Every remaining `DueReminder` in that burst is already deleted from the store. When `notify` re-watches after 100 ms, they are gone and are never notified.

  A burst of 64 or more can also come from undoing a bulk delete or complete after the reminders' times. The drop-and-rewatch design only recovers anything if the reminders are still stored, and here they are not.
- Fix: never consume more than every watcher can take. In each pass, consume at most `min over watchers of (cap(ch) - len(ch))` due reminders, in (At, id) order. If any are left, kick or re-arm with `minWait` so the next pass takes the rest. Alternatively, keep the reminders not yet sent and retry them. Add a core test with more than `reminderBuffer` due reminders and a slow watcher, checking that every one is eventually received.

### PRAC-2 [minor] A stopping scheduler can steal the new scheduler's kick
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/internal/core/reminders.go:105-113, 132-135, 161
- Rule: concurrency / races (stack review checklist).
- Evidence: `dropReminderWatcher` cancels scheduler 1 and nils `stopReminders`. A `WatchReminders` that arrives right after starts scheduler 2 at once, before scheduler 1 has woken. Both share the single `reminderKick` channel. If a `SetReminder` kicks inside that window, the `select` in scheduler 1's `waitFor` can pick the kick instead of `ctx.Done()`. Scheduler 1 then exits on the `ctx.Err()` check and the kick is lost, so scheduler 2 sleeps until its old deadline, at most `reminderCheck` (30 s). The result is a late notification for a reminder set less than 30 s ahead. The window is tiny in the app, where `notify` re-watches after 100 ms or more, but it is real.
- Fix: give each scheduler run its own kick channel (created with `stopReminders`, kept as `s.reminderKick` while it runs), or have scheduler 1 re-send the kick when it exits on `ctx.Err()`.

### PRAC-3 [minor] The picker's highlighted chip can point past the last choice after 17:00
- Where: /Users/nacx/src/git-worktrees/dayplan-reminders/ui/src/lib/components/ReminderPopover.svelte:75 (`active`), :124-126 (`move`), :184, :188
- Rule: edge-case behaviour.
- Evidence: say the picker is open at 16:59 with "Next week" highlighted (`active = 3`). At 17:00 "Later today" drops out, so `choices` has 3 items. `choices[active]` is then undefined: Enter does nothing, `aria-activedescendant` goes unset and no chip shows as active until an arrow key re-clamps the index.
- Fix: clamp `active` when `choices` shrinks, for example `$effect.pre(() => { if (active >= choices.length) active = choices.length - 1; })`. Or keep the highlight by `key` rather than by index.

## Learnings candidates
- A scheduler that consumes items before handing them to bounded, drop-on-full subscribers loses whatever does not fit. With consume-then-send streams, the at-most-once design must cap each consumed batch at the free space of the slowest watcher. Worth adding to the go stack review checklist next to the Subscribe drop rule.
