## Reviewer: architecture
## Scope checked
I reviewed `git diff ca09ddf..HEAD` in /Users/nacx/src/git-worktrees/dayplan-reminders, which covers only this branch's changes after the origin/main merge. I checked it against the brain (architecture, abstractions, conventions, learnings), design.md, settled.md and implementation-notes.md.

Code read: `.golangci.yml`, `internal/domain/reminder.go`, `internal/core/{core,planner,undo,links,pending,reminders,wait}.go`, `internal/store/sqlite/store.go`, `internal/adapter/connectapi/{server,convert}.go`, `internal/adapter/notify/{notify,doc}.go`, `main.go`, `ui/src/lib/{shell,time,minute.svelte,today.svelte}.ts`, `App.svelte`, the ReminderPopover/MiniCalendar/TaskList imports, ADR 0024, and the ADR 0001/0016 and docs/architecture.md diffs.

I grepped for leftover test-clock copies and for acceptance helpers duplicated across feature folders. The round-1 checks were green: lint, test, build and breaking.

Things that hold up:
- **Dependency directions:** domain uses stdlib only. Core declares the `LoadReminders`/`Mutation` port additions and has no new imports. Wails and macOS strings stay in `main.go`.
- **Depguard rules:** `notify` has its own rule, and the leaf/production rules for `testutil` hold.
- **Single write path:** `Service.apply` is still the only write path; Set, Clear, undo/redo and the scheduler's consumption all go through it.
- **ADR 0016 lifetime:** the scheduler starts with the first watcher and stops with the last.
- **UI boundary:** `@wailsio/runtime` values are imported only in `App.svelte`, and `shell.ts` imports types only (ADR 0023/0024).
- **Docs:** the ADR, architecture.md and the ADR 0001/0016 status lines agree with the code.
- **Extractions:** the `waitFor` and `testutil` extractions are complete. No `fixedClock`, `settableClock` or `testClock` copies remain.
- **Logged deviations:** each one in `implementation-notes.md` is architecturally sound, including `wailsShell(events)` taking the runtime's `Events` from App.

## Findings
### ARCH-1 [major] `Minute` is a second copy of `Today`'s ticker; the design missed this extraction
- Where: `ui/src/lib/minute.svelte.ts:26-55` vs `ui/src/lib/today.svelte.ts:25-52`
- Rule: check 4, "is there an extraction the design missed". The design's own extraction rule (design.md Reuse analysis, "Capped timer loop | Extract … Second copy otherwise") was applied to Go's `waitFor` but not to the TS twin. Also the abstractions catalogue rule: check before writing anything new.
- Evidence: the two classes match line for line. Both have a `$state` date, a `#next`/`#midnight` timeout, a 30 s `setInterval` check, `start`/`stop`, and a private tick that compares "same period", reassigns the date and re-arms a timeout. The only differences are the period predicate (`isSameDay` vs minute index) and the delay to the next boundary (`msUntilNextDay` vs `MINUTE_MS - now % MINUTE_MS`). The design chose "New" so that `Today` stays cheap. That argues for a separate instance, not a separate implementation.
- Fix: write one boundary ticker, e.g. `class Ticker { constructor(same: (a, b) => boolean, untilNext: (now) => number) }` in `ui/src/lib/ticker.svelte.ts`. Make `Today` and `Minute` thin instances of it, or have App build `new Ticker(isSameDay, msUntilNextDay)` and `new Ticker(sameMinute, msUntilNextMinute)`. Keep the existing tests for both.

### ARCH-2 [major] The generic acceptance helper `all` is copied in a feature folder; an identical copy already exists in subtasks
- Where: `test/acceptance/reminders/helpers_test.go:75-79` and `test/acceptance/subtasks/helpers_test.go:44-47`
- Rule: conventions.md:91 says shared acceptance helpers live in `harness/helpers.go`, feature folders keep only feature-specific helpers, and new generic helpers are added to the harness. Learnings ("Design extractions list every helper…") say reviewers grep feature helpers against other feature folders, and this has been a blocking finding in three earlier features.
- Evidence: after the main merge, both folders define `func all(t, c) harness.Snapshot { return harness.SnapshotRange(t, c, harness.DayOffset(-30), harness.DayOffset(30), 0) }` with byte-identical bodies. reminders' `read(t, c, id)` (find by id in `all`, fail if missing) is also the same idea as subtasks' `get(t, s, id)`. The copies were written in parallel on two branches. This branch is the one that now adds the second copy.
- Fix: add `harness.All(t, c)` (and, if wanted, `harness.Task(t, c, id)`) at the end of `helpers.go`. Migrate both folders and drop the local copies.

### ARCH-3 [minor] `notify.Response.Open` is a dead contract field
- Where: `internal/adapter/notify/notify.go:56-61` and `:233-236`; `main.go` `OnNotificationResponse` handler
- Rule: check 3, flag speculative interfaces (architecture.md:29, "Add an interface only at a plausible seam").
- Evidence: production never sets `Open`. `main.go` handles a click itself: `DefaultActionIdentifier` goes to `bridge.reveal`, and only snoozes are wrapped in a `notify.Response`. `Respond` returns early when `Open` is set, and only `notify_test.go:482` exercises that branch. The field implies that notify classifies responses, which it doesn't.
- Fix: drop `Open` and its early return, and document `Response` as a snooze answer. Alternatively, route every response through notify with an `OnReveal` callback, so the classification lives in one place.

## Learnings candidates
- The brain's `/Users/nacx/src/dayplan/.factory/architecture.md` and `abstractions.md` are stale for this feature: notify is missing from the layer table, the dependency rules and the wiring line; `testutil` as a leaf with production-deny rules is missing from the dependency rules; and the "Wails runtime only for window and URLs" rule doesn't yet include ADR 0024's shell facts through `ShellBridge`. The catalogue also lacks entries for `waitFor`, `testutil.Fixed`/`Settable`, `notify.Notifier`/`Run`/`Respond`, `ShellBridge`/`fakeShell`, `Minute`, `time.ts`, `ReminderPopover`/`MiniCalendar` and the reminder harness helpers. The learn phase should promote these from `docs/architecture.md` and ADR 0024.
- Suggested rule: when a design extracts a helper in one language because a second copy would otherwise exist (Go `waitFor`), its reuse analysis checks the TS twin of the same mechanism too (`Today` → `Minute`).
