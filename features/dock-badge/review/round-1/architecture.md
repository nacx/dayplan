## Reviewer: architecture
## Scope checked
I reviewed the diff `bfa446f..HEAD` in `/Users/nacx/src/git-worktrees/dayplan-dock-badge`, covering domain `Task.Pending`, core `pending.go`/`planner.go`/`core.go`, the connectapi RPCs, the new `internal/adapter/dockbadge`, `main.go` shell lifetime, the acceptance harness, `docs/architecture.md` and ADR 0016. I compared it with design.md, settled.md, implementation-notes.md, the brain, ADRs 0003, 0009 and 0016, and the depguard rules in `.golangci.yml:28-70`. I ran git diff/log and grep only, read-only. Per checks.md, lint and test already pass.

The code matches design.md. Dependencies point the right way: domain is pure; core imports only domain and stdlib; dockbadge is stdlib-only and gets its channel from `main.go` (settled ARCH-3); Wails stays in `main.go`; `wailsBadge` is not registered as a service.
- `publish` is still the single place that notifies. Undo and redo pass through it.
- Reads come from memory only (ADR 0009).
- The day watcher is started and stopped by watchers, so `New` has no side effects (ADR 0016).
- The latest-value stream is separate from `WatchChanges`.

Deviations from design.md are recorded in implementation-notes.md and hold up: the `dayDone` field, a local `settableClock` in core tests to avoid an import cycle, and `NewSettableClock`.

## Findings
### ARCH-1 [minor] dockbadge's "stdlib only" import rule is documented but not enforced by lint
- Where: `.golangci.yml:57-64` (adapters rule); `docs/architecture.md` (new `internal/adapter/dockbadge` row: may import "stdlib")
- Rule: brain `architecture.md` says the dependency rules are enforced by depguard and a violation fails `make lint`. The design's Architecture compliance table and settled ARCH-3 say dockbadge is stdlib-only.
- Evidence: The shared `adapters` depguard rule only blocks `internal/store`, Wails and the SQLite driver. A later edit that imports `internal/core` (or `api`) into `internal/adapter/dockbadge` would pass `make lint`, even though the docs now give this package a stricter rule than the other adapters. The code is compliant today.
- Fix: Add a `dockbadge` depguard rule (`files: ["**/internal/adapter/dockbadge/**", "!$test"]`) that denies `github.com/nacx/dayplan` (and Wails), so the documented rule is checked like the others.

## Learnings candidates
- The brain's `architecture.md` and `abstractions.md` are out of date:
  - `routeAPI` is no longer in `main.go`. The API/asset routing middleware is now `apphttp.Route` in `internal/adapter/apphttp` (`main.go:37,101`).
  - Neither the brain's layer table nor `docs/architecture.md` lists the `internal/adapter/apphttp` package.
  - The brain also needs the new pieces: the `dockbadge` adapter row, the `Planner.PendingCount`/`WatchPendingCount` latest-value seam, `dockbadge.Badge`, `core.Option`/`WithDayCheck`, `harness.NewClientWith`/`SettableClock`, and `Service.notifyPending` called from `publish`.
- Settable test clocks now exist in three places: the e2e `testClock`, `harness.SettableClock`, and the core `pending_test.go` `settableClock`. The "extract on the fourth copy" note in conventions.md covers `fixedClock` only; it should say whether it also covers settable clocks.
