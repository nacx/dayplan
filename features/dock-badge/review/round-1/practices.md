## Reviewer: correctness & best-practices
## Scope checked
I reviewed the diff bfa446f..HEAD: core pending.go and planner.go, domain Task.Pending, the connectapi handlers, the dockbadge adapter, main.go's lifetime, close and reopen wiring, and the harness and acceptance tests. I checked the main.go claims against the Wails v3.1.0 source: `App.cleanup` order, `WebviewWindow.Close` emitting WindowClosing, the default reopen handler, and the dock service's dispatch_sync and activation-policy check. I ran `go vet` on `./internal/... ./test/... .` and it was clean; `make lint` was already 0 issues in checks.md. I applied the Go stack review checklist. Nothing in settled.md is re-raised.

## Findings
### PRAC-1 [blocking] A new watcher after midnight leaves existing watchers stuck on the old day's count
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending.go:433-438 (with :473-476 and :500)
- Rule: Planner.WatchPendingCount contract, core.go:359-362 ("each new value whenever it changes … when the local day rolls over"), and the WatchPendingCount RPC doc in planner.proto. Also AC-4.
- Evidence: `WatchPendingCount` always recomputes `s.pending` and sets `s.pendingDay = today`, but sends the value only to the new channel. Concrete scenario:
  1. Watcher A (for example the Dock badge) has 1 on day D.
  2. Local midnight passes, and the count for D+1 is 2. The day watcher hasn't run yet: its timer can be up to 30 s late, or later after sleep/wake.
  3. Watcher B registers through the WatchPendingCount RPC. Now `s.pending=2` and `s.pendingDay=D+1`, and only B receives 2.
  4. `watchDay` then sees `DayOf(now) == s.pendingDay` and does nothing. Any later `notifyPending` that computes 2 hits `n == s.pending` and returns early.
  
  A keeps showing 1 until some command changes the count to something other than 2. The same happens when the count changed on the same call for any reason not seen by the existing watchers. The shipped app has only one watcher today (the UI doesn't call WatchPendingCount), but the API exposes this stream to any client, and the core contract is broken.
- Fix: when other watchers exist and the recomputed count differs from `s.pending`, send the new count to the existing watchers too. The simplest way is to register the channel and then run the same recount-and-send path as `notifyPending`. The first-watcher case can keep the plain prime. Add a core test: watch, move the clock past midnight, start a second watch before the day tick (use a large `WithDayCheck`), then check that the first watcher receives the new count.

### PRAC-2 [minor] "Retried on the next value" doesn't hold when the count stays the same
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/adapter/dockbadge/dockbadge.go:196-198
- Rule: Go checklist, errors are never ignored silently; the doc comment should match what the code does.
- Evidence: the core sends only when the count changes (pending.go:474). If `Set` fails, the badge stays wrong until the count changes. In Wails, `setBadge` returns "failed to set badge" whenever the activation policy isn't Regular (`pkg/services/dock/dock_darwin.go` setBadge). If the very first value fails, there is no retry at all.
- Fix: reword the comment ("it is reapplied when the count next changes"). Alternatively, keep the last count and retry it on a short timer after a failure. This only matters if a failure is realistic; today it would take a policy change.

### PRAC-3 [minor] `dayDone` is a production field used only by tests
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/planner.go:61-64, pending.go:56-59 and :74
- Rule: Simplification, dead code.
- Evidence: the only readers of `dayDone` are in pending_test.go (`TestDayWatcherStopsWithLastWatcher`). Production code creates and closes it but never waits on it.
- Fix: either keep it with a comment saying it exists so tests can observe that the watcher stopped, or have the tests observe shutdown another way.

### PRAC-4 [minor] First functional option in a project that uses an options struct; `WithDayCheck(d<=0)` busy-loops
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/core.go:84-93, pending.go:491
- Rule: Go stack checklist ("functional options only if the project uses them"). The existing pattern is `apphttp.Options` struct. ADR 0016 names `WithDayCheck`, so this may be an accepted choice.
- Evidence:
  - `Option func(*Service)` is the only functional option in the repo.
  - The doc says `d > 0`, but nothing enforces it. With `WithDayCheck(0)`, `max(min(x, 0), 1ms)` makes the day watcher wake every 1 ms while the count is watched.
- Fix: ignore non-positive values in `WithDayCheck`, keeping the default. If the ADR doesn't intend functional options, switch to an options struct to match the rest of the project.

### PRAC-5 [minor] Polling sleep in a core test helper
- Where: /Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending_test.go:833-848 (`waitPendingDay`)
- Rule: Go checklist, "Tests: no sleeps — use clocks/fakes".
- Evidence: the helper polls `s.pendingDay` under `mu` with `time.Sleep(time.Millisecond)` until a 5 s deadline.
- Fix: acceptable as bounded polling. A cleaner option is to inject a fake timer source so the test can step the day watcher deterministically.

## Learnings candidates
- In a latest-value stream, any path that updates the shared "last sent" state (`s.pending`/`s.pendingDay`) must also send the new value to every subscriber. Otherwise existing subscribers silently miss updates, as in PRAC-1. Worth a brain rule next to the "derived values get latest-value streams" decision in ADR 0016.
