# Implementation notes: dock-badge

## Slice 0 — Contracts (d3707fe)
- `Service.dayCheck time.Duration` field added in `planner.go` (default `DefaultDayCheck`); `New` applies `opts` before loading tasks. Slice 2 adds the other pending fields (`pendingSubs`, `pending`, `pendingDay`, `stopDay`).
- Stubs silence revive's unused-parameter with `_ = x` (`Task.Pending`, `dockbadge.Label`, `dockbadge.Run`); remove them when implementing.
- `harness.NewSettableClock(now) *SettableClock` constructor added alongside `SettableClock` (mutex, `Now`, `Set`), since the zero value has no useful time. `NewClient(t)` now calls `NewClientWith(t, fixedClock(Now))`.
- ADR is `docs/adr/0016-pending-count-and-background-lifetime.md` (0016 was free on main and drag-reorder at the time).
- `docs/architecture.md`: dockbadge row in the package table (may import: stdlib), and two seam rows ("Core → consumers (derived value)" and "App → OS icon badge").
- `make breaking` in a worktree: `make breaking BREAKING_BASE=main` works (base ref is local `main`).
- [slice 0] Added `harness.NewSettableClock` constructor not named in the plan — the struct has unexported fields, so callers in another package need it to set the start time.

## Slice 1 — Pending count in domain and core (d813301)
- `Service.countPending(today domain.Day) int` in `internal/core/pending.go`; callers hold `mu`. Slice 2's `notifyPending` and watch registration should reuse it.
- `PendingCount` reads the clock before taking `mu` (same as `AddTask`), then counts under `mu`. It never errors today.
- `GetPendingCount` maps errors with `toConnectError`; `int32(n) //nolint:gosec`.
- Core tests in `internal/core/pending_test.go`: `TestPendingCount` builds a fresh `Service` per clock (`fixedClock(t)`) over one `memStore` fixture with subtasks and a snoozed task (today 3, next day 4, snooze day 5); `TestPendingCountFollowsCommands` checks add/complete/uncomplete. Slice 2's watch tests can go in the same file.

## Slice 2 — Watch stream, change notifications and the day watcher (2e66f17)
- `pending.go`: `WatchPendingCount` recounts + stores `pending`/`pendingDay` on every registration, primes the channel under `mu`, and starts `watchDay` (with its own `context.Background()`-derived ctx) when `stopDay == nil`. The per-watch ctx goroutine (like `Subscribe`'s) unregisters, closes the channel and, on the last watcher, calls `stopDay` and nils `stopDay`/`dayDone`. `notifyPending` (end of `publish`) returns early with no watchers, always stores `pendingDay`, and sends only on a changed count with drain-then-send under `mu`.
- `watchDay` waits `max(min(untilNextLocalMidnight(now), dayCheck), minDayWait=1ms)` and re-checks its own `ctx.Err()` after taking `mu`, so a stopped watcher never acts even if a new one has started. `untilNextLocalMidnight` uses `now.Location()` (clock times are local in the app).
- `connectapi.WatchPendingCount` forwards counts; returns nil when ctx is done or the channel closes (no Aborted: the stream never falls behind).
- Slice 3 (`dockbadge.Run`) can rely on: the first value arrives immediately (primed), the channel never closes on its own except when its ctx is done, and values are only sent on change (but `Run` should still be idempotent).
- Benchmark (M4 Pro, 10k tasks): `BenchmarkPublishWithPendingWatcher` ~380 µs/op for a complete + uncomplete, vs ~1.3 µs/op with no watcher, so `notifyPending` costs ~190 µs per count-changing command (the design guessed tens of µs; map iteration copying 10k `Task` values dominates). Well inside the 16 ms budget.
- [slice 2] Added a `Service.dayDone chan struct{}` field (closed when the day-watcher goroutine returns) not listed in design.md's fields — the "watcher goroutine stops with the last watcher" unit test waits on it instead of counting goroutines or sleeping.
- [slice 2] Core tests have their own small `settableClock` in `pending_test.go` (the core package can't import `test/acceptance/harness`: import cycle). `waitPendingDay` polls `s.pendingDay` (1 ms steps, 5 s deadline) to prove a same-count rollover was checked before asserting no send.

## Slice 3 — Dock badge adapter and shell lifetime (5c1f70b)
- `dockbadge.Run` loops on `select` over `ctx.Done()` and `counts`; it maps every value through an unexported `show(badge, n)` (`Label(n) == ""` → `Remove`, else `Set`). It does not dedupe values (the core only sends changes; a repeated value just re-sets the same label, which is also how a failed `Set` gets retried).
- `main.go`: `badgeCtx, stopBadge := context.WithCancel(ctx)` (plus `defer stopBadge()`), `quitting`/`closed` are `atomic.Bool`. `OnShutdown` stores `quitting` and calls `stopBadge`. `wailsBadge{dock *dock.DockService}` sits next to `openLog`; `dock.New()` is built inside the `ApplicationStarted` listener and never registered as a service (the darwin `Startup` is a no-op, so `SetBadge` works unregistered).
- Tests: `fakeBadge` records calls as `"set:<label>"`/`"remove"`; `failSet` fails the next `Set` once. Run is driven over a pre-filled closed channel; the ctx test uses an unbuffered never-closed channel with a 5 s guard.
- Manual verification (agent, non-interactive): ran this worktree's `bin/dayplan.app` (the bundle `make install` copies) with `DAYPLAN_DB`/`DAYPLAN_LOG` on a copy of the user's DB. `lsappinfo info -long <ASN>` shows `"StatusLabel"={ "label"="10" }` = expected 10; `open -a` on the running app (a reopen event) kept one process; `tell application "<bundle path>" to quit` left no process, twice; relaunch showed the same badge. Close/Cmd+W, the 1.5 s fallback guard, Dock-click state restore, live badge updates and quit-while-hidden still need a human (no Accessibility permission for System Events; no external API consumer: the API has no TCP port).
- Gotcha: `lsappinfo info -only StatusLabel <ASN>` prints `[ NULL ]` even when the badge is set; use `lsappinfo info -long "ASN:0x…"` (no trailing colon) and grep `StatusLabel`.
- [slice 4] `Task.Pending` is now `ParentID == "" && !Done() && !Day.After(today)`; snooze cases removed from the domain table test and the core `TestPendingCount` (snoozed fixtures + "snooze day" case dropped; counts today 3, next day 4, before everything 0). GetPendingCount proto comment updated and regenerated (connect Go, OpenAPI, TS). README AC-5 row marked withdrawn. ADR 0016 had no snooze mention. `SnoozedUntil` field/column/proto field left in place for #9.
- [slice 4] `make check` fails on a dirty tree by design (it checks generation left nothing uncommitted); run it after committing.

## Fix round 1 (c931e07)
- FX-1: `WatchPendingCount` recounts directly only for the first watcher; with existing watchers it calls `notifyPending` (which fans a changed count out with drain-then-send and always updates `pendingDay`), then primes the new channel with `s.pending`. Test: `TestWatchPendingCountNewWatchUpdatesExistingWatchers` (`WithDayCheck(time.Hour)` so only the registration sees the rollover; also asserts a same-count registration sends nothing to existing watchers).
- FX-2: depguard rule `dockbadge` (`**/internal/adapter/dockbadge/**`, `!$test`) denies `github.com/nacx/dayplan` and `github.com/wailsapp/wails`. Verified it fires with a temporary `internal/domain` import.
- FX-3: `WithDayCheck` ignores d <= 0 (test `TestWithDayCheckIgnoresNonPositive`); proto docs: GetPendingCount errors = INTERNAL on unexpected core failure, WatchPendingCount ends with OK on shutdown and clients resubscribe (regenerated); `dockbadge.Run` doc: failed Set/Remove is not retried, reapplied on the next count change; `dayDone` field comment.
- README manual checklist: "close while full screen, then Dock click" and "minimize, then Dock click".
