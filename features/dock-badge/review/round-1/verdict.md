# Round 1 verdict: FIX
One verified blocking bug in the core contract: a new `WatchPendingCount` registration after midnight leaves existing watchers stuck on the old count (API-1 = PRAC-1). It is a small, local fix, so this goes to a FIX round and not an escalation. SPEC-1 does not hold as written: a window that has never been shown can't be closed. All checks are green. The manual installed-app checks (AC-6..AC-9) are with the human by design and are not implementer work.

## Fix brief

### FX-1 (from API-1, PRAC-1) New watcher registration must fan a changed count out to existing watchers
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending.go:48-65` (`WatchPendingCount`), interacting with `notifyPending` (:84-102) and `watchDay` (:117). I checked this myself. Every registration recounts and overwrites the shared `s.pending`/`s.pendingDay`, but sends the result only to the new channel. Here is the failure:
  1. Watcher A (the Dock badge) has 5 for day D.
  2. Midnight passes. The day watcher hasn't fired yet: it can be up to `dayCheck` late, or later after sleep/wake.
  3. Watcher B registers and gets 3 for D+1, so `s.pending=3` and `s.pendingDay=D+1`.
  4. `watchDay` then sees no day change, and `notifyPending` sees no count change.
  5. A stays at 5 indefinitely. This breaks the proto/core contract ("each new value whenever it changes… or because the local day rolled over") and AC-4.
- **Expected outcome:**
  - When a watcher registers while others already exist and the recount differs from `s.pending`, every existing watcher gets the new count. Use the same latest-value drain-then-send as `notifyPending`.
  - The new channel always gets exactly one primed value, the current count, whether or not the count changed.
  - The first-watcher case keeps its current behaviour: it recounts because the state is stale while nobody watches.
  - Reusing the `notifyPending` path is preferred over duplicating its loop.
- **Test:** add a core unit test. Watcher A registers. The settable clock moves past midnight so the count changes. Watcher B registers before any day tick (use a large `WithDayCheck`). Assert that A receives the new count and B's primed value equals it. Also check that a same-count second registration sends nothing extra to A.

### FX-2 (from ARCH-1) Enforce dockbadge's stdlib-only rule in depguard
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-dock-badge/.golangci.yml` (adapter rules, about :57-64).
- **Problem:** `docs/architecture.md`, settled ARCH-3 and design.md say `internal/adapter/dockbadge` imports only the stdlib, but no lint rule checks it. The brain states that dependency rules are depguard-enforced.
- **Expected outcome:** a depguard rule for `**/internal/adapter/dockbadge/**` (excluding tests) that denies `github.com/nacx/dayplan` and Wails imports. `make lint` stays at 0 issues.

### FX-3 (from API-2, PRAC-2, PRAC-3, PRAC-4) Small doc and guard corrections in the files touched by FX-1
- **`/Users/nacx/src/git-worktrees/dayplan-dock-badge/api/dayplan/v1/planner.proto`:**
  - The `GetPendingCount` doc should name INTERNAL as the only error, on an unexpected core failure.
  - The `WatchPendingCount` doc should say the stream ends with OK on server shutdown, and that clients resubscribe if they still want updates.
  - Regenerate the generated code. `make breaking BREAKING_BASE=main` must still pass.
- **`/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/adapter/dockbadge/dockbadge.go` (about :196-198):** make the comment about failed `Set` say what really happens: the label is reapplied when the count next changes. No retry timer is required; the spec edge case only says "the next change retries".
- **`/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/core.go` (`WithDayCheck`, about :84-93):** ignore non-positive durations and keep the default, so `WithDayCheck(0)` can't make the day watcher wake every 1 ms.
- **`/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/planner.go` (`dayDone` field):** add a one-line comment saying the field exists so tests can see that the day watcher stopped.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | major | Settable test clock in three copies (`harness.SettableClock`, core `settableClock`, e2e `testClock`) | Test-only code. The core can't import the acceptance harness, so the fix means a new `internal/testutil` package and touching the e2e server, which is a cross-feature refactor better done as its own change. The "fourth copy" row in conventions.md is unclear about settable variants. Raise it at learn time (see Learnings) and decide the shared home then. |
| CONS-2 | major | dock-badge acceptance helpers duplicate today-list's | The acceptance packages are frozen per-feature artifacts written before implementation, and moving helpers into the harness means editing today-list's acceptance tests too. Do it as a separate harness cleanup, and record the rule "shared acceptance helpers live in `test/acceptance/harness`" now so the next feature doesn't add a third copy. |
| SPEC-1 | minor (downgraded from blocking) | UI's startup `Window.Show()` doesn't check `closed` | See Rejected for why the claim as written is wrong. One narrow race remains: the Go fallback shows the window (UI load slower than 1.5 s) or a Dock click shows it during launch, the user closes it, and only then does the UI's first Show run and reopen it. This needs a load slower than 1.5 s and a close inside that window. Revisit if it shows up in the manual checks. |
| SPEC-2 / TEST-1 | minor | AC-6..AC-9 not yet verified on the installed app | Pending with the human by design. Required before sign-off, but not implementer work. The README checklist should also cover UX-1's cases. |
| UX-1 | minor | Hide/reopen when full screen or minimized not verified | Speculative and unconfirmed. Add "close while full screen, then Dock click" and "minimize, then Dock click" to the human's manual checklist. Add `UnMinimise`/`Restore` only if a case fails. |
| PRAC-5 | minor | Polling sleep in `waitPendingDay` | Bounded, condition-based poll with a 5 s deadline. It isn't flaky and the reviewer considers it acceptable. A fake timer source isn't worth the churn. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 (as blocking) | The scenario "user closes before the window first shows" can't happen. The window is created `Hidden: true` and never ordered front, so it can't be key. Cmd+W/Close Window is `performClose:` sent to the key window (Wails `menuitem_selectors_darwin.go:21`), and the red button isn't visible. The spec edge case ("the startup show fallback must not reopen a window the user closed") is met by the `closed` guard at `main.go` `time.AfterFunc`. The residual race is deferred above. |

## Re-review scope for next round
api (API-1), practices (PRAC-1), consistency (always). `make lint` covers FX-2, so architecture is not needed.

## Learnings candidates
- **Latest-value streams** (conventions.md, Concurrency/Change stream, or ADR 0016 note): any path that updates the shared "last sent" state (a new registration, a reconnect, a recount) must send a changed value to every existing subscriber, not just the caller. Raised by both API and practices.
- **Test clock doubles** (conventions.md "Do NOT imitate" row): the row is stale. There are now 3 `fixedClock` copies plus 3 settable clocks. Decide whether the "fourth copy" threshold covers settable variants and name the extraction home (for example `internal/testutil`).
- **Acceptance helpers:** generic acceptance helpers shared across features (add, complete, undo, dayOffset) live in `test/acceptance/harness` as exported functions that take a client.
- **Brain drift** (architecture.md/abstractions.md):
  - `routeAPI` moved to `apphttp.Route` in `internal/adapter/apphttp`. That package is missing from the layer tables.
  - Add the new pieces: the dockbadge adapter row, the `PendingCount`/`WatchPendingCount` latest-value seam, `core.Option`/`WithDayCheck` (the first functional option, an ADR 0016 choice), `harness.NewClientWith`/`SettableClock`, and `notifyPending` called from `publish`.
- **Window-lifetime checklist:** a "don't reopen a window the user closed" rule must cover every path that can show the window (UI-initiated and Go-initiated). Manual checks should include full-screen and minimized close/reopen.
- **Documented layer rules need depguard:** a dependency rule stricter than its layer's shared rule needs its own depguard rule when it is introduced.

Inputs I read: `/Users/nacx/src/dayplan/.factory/features/dock-badge/review/round-1/*.md`, `spec.md`, `settled.md`, `implementation-notes.md`. I verified the code in `/Users/nacx/src/git-worktrees/dayplan-dock-badge/internal/core/pending.go`, `/Users/nacx/src/git-worktrees/dayplan-dock-badge/main.go`, `/Users/nacx/src/git-worktrees/dayplan-dock-badge/ui/src/App.svelte`, and the Wails v3.1.0 darwin window and menu sources.
