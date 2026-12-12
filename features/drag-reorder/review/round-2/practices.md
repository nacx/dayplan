## Reviewer: practices
## Scope checked
I reviewed e13839d..HEAD: the merge 88b2d72 and the round-1 fix commit 57eb783. I also checked the feature as a whole against main (`git diff origin/main...HEAD`).
- **Code read:** `planMove` and `keyboardDrop` in `ui/src/lib/order.ts`; `TaskStore.dayTasks`, `#coverEarlierDays`, `#queueLoad`, `#loadRest`, `#resync` and `inDay` in `ui/src/lib/stores/tasks.svelte.ts`; the `TaskList.svelte` callers; the new unit, store and e2e tests.
- **Merged Go code:** `MoveTask` and `siblings` in core, `stepKind` in undo, `server.go` and `convert.go`. I also checked that moves go through `publish`, which calls `notifyPending`, so main's dock-badge pending count stays current.
- **Merge:** `git show --cc` shows no hand-resolved hunks. The two-dot and three-dot diffs against origin/main are identical (52 files, +4690/-645), so none of main's changes were dropped, including in `TaskRow.svelte`.
- **Lint:** I ran `make lint` in the worktree and it exited 0. This round's checks.md also records `make lint` and `make test` as green.

## Findings
### PRAC-1 [minor] Earlier days are only covered at startup and after a resync, so a carried task that arrives later still breaks moves within its block
- Where: ui/src/lib/stores/tasks.svelte.ts:198-207 (start), :269-278 (`#coverEarlierDays`), :340-342 (`#resync`)
- Rule: round-1 verdict FX-1 says another day's block must use that day's full order. Old days must "either work or fail the way a stale view does".
- Evidence: `#coverEarlierDays` scans `#base` only at those two points. Change events never trigger it.
  - **Failure scenario:** another consumer of the public API adds a task to day D, which is 50 days ago, or moves a task there. ADR 0016 keeps the app running in the background, so this can happen long after startup. The event brings the task in as carried over, and D's completed tasks are never loaded.
  - When D has a completed task between two carried ones, every Alt+Arrow or drag inside D's block sends neighbours that aren't adjacent. The core returns FAILED_PRECONDITION and the UI rolls back with "Couldn't save".
  - Retrying doesn't help, unlike a normal stale view. Only a restart or a stream resync fixes it.
  - The UI itself only adds tasks to today or to the viewed day, which is already loaded, so this needs a second client. That is why I rated it minor.
- Fix: also run `#coverEarlierDays()` at the end of `#applyEvent`. It is cheap: it skips days already in `#earlierDays` and days inside the range. Alternatively, record in implementation-notes that only the start and resync are covered.

### PRAC-2 [minor] Old days are loaded one request at a time in the shared load chain, which can delay navigation loads and live events
- Where: ui/src/lib/stores/tasks.svelte.ts:269-278, together with `#queueLoad` at :231-236
- Rule: tenets, "never wait".
- Evidence:
  - Each old day becomes its own `getSnapshot` call, queued on `#loading`.
  - The same chain carries `cover()`, which loads the days the user navigates to, and `#resync`.
  - Each queued load sets `#buffered = []`, so events from the change stream are held until that load finishes.
  - The days include every old day a loaded task belongs to, not only carried-over ones. A task from day -60 completed within the range counts too.
- Failure scenario: a user with many distinct old days (say 50+) opens the app and steps past the ±42-day range. That day's load waits behind every old-day load, and other clients' changes are held back meanwhile.
- Severity: minor. Against the local core each request takes milliseconds, and the @perf spec doesn't cover startup.
- Fix: possibly batch the days into one request. `GetSnapshot` takes a single range, so one call from the earliest old day to `loadedFrom - 1` would also load days that aren't needed. A better option is to load these days lazily, the first time `planMove` targets a day outside the range. Revisit if startup traffic becomes noticeable.

## Learnings candidates
- **conventions.md "Prediction mirrors":** add the round-1 candidate. UI logic about another day's order (neighbours, ranks, no-op checks) must read that day's full order (`TaskStore.dayTasks`), not the view's `dayOrder`/`inDay`. Days before the loaded range need their own load (`#coverEarlierDays`).
- **abstractions.md:** add `TaskStore.dayTasks`, the `DayTasks` type in order.ts, and the store's `compareTasks` (which mirrors `core.compareTasks`).
