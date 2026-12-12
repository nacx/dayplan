# Plan: Dock badge with pending tasks; close keeps the app running
Branch: dock-badge · Worktree: /Users/nacx/src/git-worktrees/dayplan-dock-badge

Green = `make check` (gen + license + format, clean tree), `make lint`, `make test`, `make build`
(project.md → Toolchain). A fresh worktree needs `make ui-build` once before `make lint`/`go build`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type and signature from design.md "Interfaces & contracts" and "API design" exists
  and compiles, with no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`: add the `GetPendingCount` RPC (`GET /v1/pendingCount`,
    `NO_SIDE_EFFECTS`) and the `WatchPendingCount` stream after `WatchChanges`, and the 4 messages
    at the end of the file, exactly as in design.md, with `int32 count` and full doc comments.
    Then run `make gen` and commit the generated Go, TS and OpenAPI.
  - `internal/domain/task.go`: `func (t Task) Pending(today Day) bool` that returns `false` (stub).
  - `internal/core/core.go`: add `PendingCount` and `WatchPendingCount` to `Planner`; add
    `Option`, `DefaultDayCheck`, `WithDayCheck`, and the variadic `opts ...Option` on `New`.
  - `internal/core/pending.go` (new): the stubs. `PendingCount` returns
    `0, errors.New("not implemented")`. `WatchPendingCount` returns a channel that closes on
    `ctx.Done()`.
  - `internal/adapter/connectapi/server.go`: `GetPendingCount` and `WatchPendingCount` handlers
    returning `CodeUnimplemented`.
  - `internal/adapter/dockbadge/dockbadge.go` (new, with `doc.go`-style package comment):
    - the `Badge` interface;
    - `Label(n int) string` and `Run(ctx, counts <-chan int, badge Badge, log *slog.Logger)` as stubs.
  - `test/acceptance/harness/harness.go`: add an exported `SettableClock` (mutex, `Now`, `Set`)
    and `NewClientWith(t, clock core.Clock, opts ...core.Option)`. `NewClient` calls it with
    `fixedClock(Now)`.
  - `docs/adr/NNNN-pending-count-and-background-lifetime.md`: re-check the highest number in
    `docs/adr` (0015 on base; `drag-reorder` may have taken 0016) right before writing it. The
    content is listed under design.md → "Proposed ADRs".
  - `docs/architecture.md`: add an `internal/adapter/dockbadge` layer row, and `WatchPendingCount`
    and `Badge` seam rows.
- Done when: green (lint includes buf COMMENTS and depguard; `make breaking` vs main is clean).

## Slice 1 — Pending count in domain and core
- ACs: AC-1, AC-2, AC-5
- Files: `internal/domain/task.go` (`Pending`), `internal/domain/task_test.go`,
  `internal/core/pending.go` (`countPending`, `PendingCount`), `internal/core/pending_test.go`,
  `internal/adapter/connectapi/server.go` (`GetPendingCount`: `int32(n) //nolint:gosec` with the
  reason, as in convert.go:74).
- Reuse: `domain.DayOf`, `core.Clock`, `Task.Done`, `Day.After`; `memStore`, `fixedClock`,
  `newService` from planner_test.go.
- Unit tests to add:
  - A `Task.Pending` table test covering: top-level vs subtask; Todo, Doing and Done; past, today
    and future day; a task
    completed today on an earlier day.
  - A core `PendingCount` test over a `memStore` fixture (subtasks, done, future), also with
    the clock moved forward.
- Acceptance tests to turn green: AC-1, AC-2.
- Done when: green.
- Depends on: 0

## Slice 2 — Watch stream, change notifications and the day watcher
- ACs: AC-3, AC-4
- Files: `internal/core/pending.go` (`notifyPending`, `WatchPendingCount`, `watchDay`,
  `untilNextLocalMidnight`), `internal/core/planner.go` (`publish` calls `notifyPending`;
  `New` applies the options), `internal/core/pending_test.go`, `internal/core/planner_test.go`
  (benchmark), `internal/adapter/connectapi/server.go` (`WatchPendingCount`: forward values until
  ctx is done or the channel closes).
- Reuse: `Service.publish`, `Subscribe`'s ctx-cancel goroutine pattern, `Clock`.
- Rules from design.md that must hold literally:
  - Every registration recounts and stores `pending` and `pendingDay` before priming the channel
    (API-1/ARCH-1).
  - `notifyPending` always stores `pendingDay` (ARCH-2).
  - Channels have buffer 1 with latest-value semantics: drain, then send. They never block or drop.
  - The day watcher starts with the first watcher and stops with the last.
- Unit tests to add:
  - Prime value on watch.
  - A change event after each command, undo and redo.
  - No send when the count doesn't change (verified with a marker change, not a timeout).
  - Latest-value behaviour when the reader is slow.
  - Watch, unwatch, change, watch again, change back (stale baseline).
  - Rollover with a fake clock and `WithDayCheck(time.Millisecond)`: count changes, and no send
    when the count is the same.
  - `untilNextLocalMidnight` across a DST day in `Europe/Madrid`.
  - The watcher goroutine stops when the last watcher leaves (no goroutine leak under `-race`).
  - `BenchmarkPublishWithPendingWatcher` at 10k tasks.
- Acceptance tests to turn green: AC-3, AC-4 (`NewClientWith(SettableClock, WithDayCheck(ms))`).
- Existing tests that may break: tests that build a `Planner` fake or that count goroutines. None
  are known: `Planner` has a single implementation, so check `grep -rn "core.Planner"` for test
  doubles.
- Done when: green.
- Depends on: 1

## Slice 3 — Dock badge adapter and shell lifetime
- ACs: AC-6, AC-7, AC-8, AC-9
- Files:
  - `internal/adapter/dockbadge/dockbadge.go` and `dockbadge_test.go`.
  - `main.go`:
    - `wailsBadge` over `dock.New()`, not registered as a service;
    - `ApplicationShouldTerminateAfterLastWindowClosed: false`;
    - `OnShutdown` sets `quitting` and cancels `badgeCtx`;
    - a `WindowClosing` hook that hides the window and calls `Cancel` unless quitting, and sets
      `closed`;
    - a reopen listener that calls `Show` and `Focus`;
    - the `closed` guard on the `showFallback`;
    - `dockbadge.Run` started in a goroutine on `ApplicationStarted`.
  - `test/acceptance/dock-badge/README.md`: add the manual checklist for AC-6 to AC-9 ("tested:
    manual, installed app").
- Unit tests to add:
  - `Label`: 0 and negative → "", 1, 142.
  - `Run` with a `fakeBadge` and a plain channel:
    - n → `Set("n")`, 0 → `Remove`;
    - a `Set` error is logged at Warn, and the next value retries;
    - `Run` returns when the channel closes or ctx is done.
- Acceptance tests to turn green: none (shell behaviour). Before done, verify manually: run
  `make install`, launch the installed app, and check that:
  - the badge shows the right count and updates on complete and undo;
  - the red button and Cmd+W hide the window, and the badge keeps updating (e.g. change the clock,
    or wait for midnight, or use a second client through the API);
  - a Dock click restores the same day, selection and undo history;
  - Cmd+Q, both with the window shown and hidden, leaves no process;
  - closing within 1.5 s of launch keeps the window hidden.
- Done when: green, and the manual checklist has passed on the installed app.
- Depends on: 2

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 1 ✓ |
| AC-2 | 1 ✓ |
| AC-3 | 2 ✓ |
| AC-4 | 2 ✓ |
| ~~AC-5~~ | withdrawn (snooze removed, 2026-12-02); slice 4 removes its tests |
| AC-6 | 3 ✓ unit (manual pending) |
| AC-7 | 3 (manual) |
| AC-8 | 3 (manual) |
| AC-9 | 3 (manual) |

## Slice 4 — Drop snooze from the pending count
- ACs: none (AC-5 withdrawn)
- Goal: snooze was removed from the product (settled 2026-12-02); `Task.Pending` and its tests
  must not reference `SnoozedUntil`, so #9 can delete the field without touching badge code.
  Don't remove the field itself (that is #9's job).
- Files: `internal/domain/task.go` (`Pending` rule + doc), `internal/domain/task_test.go`
  (drop snooze cases), `internal/core/pending_test.go` (drop snoozed fixtures and the snooze-day
  case), `api/dayplan/v1/planner.proto` (`GetPendingCount` comment; then `make gen`),
  `test/acceptance/dock-badge/README.md` (AC-5 withdrawn), `docs/adr/0016-*` if it mentions snooze.
- Done when: green, and `grep -rn -i snooz` finds nothing in badge code, tests or docs added by this feature.
- Depends on: 3
