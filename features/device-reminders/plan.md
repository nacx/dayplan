# Plan: Reminders across devices (synced consumption, late-reminder hold, WatchNextReminder)
Branch: device-reminders · Worktree: /Users/nacx/src/git-worktrees/dayplan-device-reminders · Target: mobile

Green = `make lint`, `make test` (unit + acceptance, `-race`), `make check` (clean tree after gen +
license + format), `make breaking BREAKING_BASE=origin/mobile`. Run `make ui-build` once first,
because `main.go` embeds `ui/dist`. `make test-e2e` runs at the end only: there is no UI change, but
the e2e server wires the core.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, port, RPC and harness seam compiles, with no behavior.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - `WatchNextReminder` RPC after `WatchReminders`.
    - `WatchNextReminderRequest`/`Response` appended after `DueReminder`.
    - The `WatchReminders` doc and `Task.remind_at` doc fixes, including the hold paragraph
      (design → API design).
  - `make gen` outputs: `api/gen/...`, `ui/src/gen/...`.
  - `internal/core/core.go`:
    - the `Syncer` interface with its lock-order doc, and `HoldMax`;
    - `WithLogger` (a `log *slog.Logger` field on `Service`, defaulting to a discard handler);
    - `Planner.WatchNextReminder`.
  - `internal/core/reminders.go`: `UseSyncer`, which stores the port under `mu` and is not read yet.
  - `internal/core/next.go`: a `WatchNextReminder` stub that returns a channel closed when ctx ends
    and never sends.
  - `internal/adapter/connectapi/server.go`: `WatchNextReminder` returns `connect.CodeUnimplemented`.
  - `internal/adapter/syncclient/attempt.go`:
    - `var _ core.Syncer = (*Client)(nil)`;
    - a `Paired` stub that returns false;
    - an `Attempt` stub that returns a closed channel.
  - `main.go`: `core.New(ctx, store, clock, core.WithLogger(logger))`, then
    `planner.UseSyncer(syncer)` right after `syncclient.New`.
  - Harness:
    - `test/acceptance/harness/syncer.go`: `FakeSyncer`. It has a settable `Paired`, and `Attempt`
      returns a channel per call. `Finish()` closes every channel handed out so far. It also counts
      attempts and offers `Calls()`/`WaitAttempt(t)` so a test can see that a hold started.
    - `NewDesktopWith(t, start, coreOpts []core.Option, opts ...syncclient.Option)`.
      `Desktop.newClient` calls `d.Planner().UseSyncer(d.client)`, so it is bound again after
      `Restart`.
    - A `WatchNextReminder` stream helper next to the `WatchReminders` one (`helpers.go:449`).
- Done when: `make lint`, `make test` (existing tests green), `make check` and
  `make breaking BREAKING_BASE=origin/mobile` all pass.

## Slice 1 — Late-reminder hold in the core scheduler
- ACs: AC-6, AC-9, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16. These are exercised with
  `harness.FakeSyncer`: "a sync attempt finishes" = `Finish()`, with an `Exchange` first when the
  pass brings news.
- Files: `internal/core/reminders.go`, `internal/core/reminders_test.go`.
  - Add a `held map[string]heldReminder` to the `Service` fields.
  - `fireDue` partitions due reminders into fresh, late+held and late+released:
    - It calls `Paired` once, only when there are new late reminders.
    - It calls `Attempt` once per batch.
    - It starts one wake goroutine per batch, which selects on `done` or `schedCtx` and then calls
      `kickReminders` under `mu`.
  - Re-evaluating a held reminder:
    - not active or not due → drop it and log "dropped";
    - a different `at` → drop the held entry. It is then due later, or held again if it is still
      late;
    - released (`done` closed, or `now ≥ since+HoldMax`) → consume it, deliver it marked late, and
      log "released" with reason `synced` or `timed out`.
  - Add `nextUnheld()` and use it in the loop: `wait = min(check, nextUnheld−now, earliest
    deadline−now)`.
  - `dropReminderWatcher` clears `held` when the last watcher leaves.
  - `UseSyncer(nil)` means there is no hold.
- Reuse: `waitFor`, `kickReminders`, `reminderOf`, the `fireDue` room logic.
- Unit tests to add (a table of a fake `Syncer` plus a settable clock):
  - fresh reminders are delivered at once;
  - a late one is held, then released by `done`;
  - a late one is held, then released by the deadline;
  - one consumed or cleared meanwhile is dropped;
  - one moved to a future instant waits for it;
  - an unpaired device has no hold;
  - a new late batch during a hold gets its own `Attempt`;
  - the watcher leaves → `held` is cleared;
  - **no spin**: during a hold with `WithReminderCheck(time.Hour)`, the store's `Apply` and `fireDue`
    run O(1) times before the deadline;
  - the wake goroutine exits when the scheduler stops;
  - log lines with reasons, task IDs, and no titles (a debug buffer).
- Acceptance tests to turn green: AC-6, 9, 10, 11, 12, 13, 14, 15, 16 (the fake-syncer variants).
- Done when: green.
- Depends on: 0

## Slice 2 — The sync client as core.Syncer
- ACs: AC-7, AC-8 (real Desktop + SyncStack), AC-9 offline (`Proxy().Cut()`), AC-11 (pass in flight)
- Files: `internal/adapter/syncclient/{attempt.go,attempt_test.go,loop.go,client.go}`, plus the
  harness `Desktop` binding already added in slice 0.
  - Pass numbering:
    - `passStarted()` at the start of `runPass` and `SyncOnce`'s pass;
    - `passFinished(n)` at the end, unless the pass ended `classCanceled`; it closes waiters
      registered with `after < n`.
  - `Paired(ctx)` reads `store.SyncState`.
  - `Attempt(ctx)`:
    - closed at once when unpaired or `Progress.Unauthorized`;
    - otherwise it registers a waiter at the current count and sends on `c.attempt` (buffer 1).
  - In the loop, `case <-c.attempt:` runs `reconcile()`, sets `needSync = true` and
    `waiting = false`, and calls `stopTimer(retry)`.
  - `releaseAll` is called when the loop parks (in both places that set `parked`) and when
    `reconcile` finds the device unpaired. It is never called on Stop.
  - The waiter mutex is a leaf lock.
- Reuse: the loop's `kick` path and `reconcile`.
- Unit tests to add:
  - a waiter isn't released by a pass in flight at registration, but is released by the next;
  - released by a failed pass (offline) and by an unauthorized pass;
  - not released by a cancelled pass or by `Stop`;
  - released at once when unpaired or parked;
  - `attempt` ends a backoff wait while `Kick` doesn't (existing behavior);
  - `Paired` works before `Start`.
- Acceptance tests to turn green: AC-7, AC-8, AC-9 (offline variant), AC-11 (Desktop variant, if the
  test writer adds it).
- Done when: green.
- Depends on: 0, 1

## Slice 3 — WatchNextReminder
- ACs: AC-17, AC-18, AC-19, AC-20, AC-21, AC-22
- Files:
  - `internal/core/next.go` and `internal/core/next_test.go`. It is a twin of `pending.go`, with
    `nextSubs`, `next` and a primed buffer-1 channel; there is no helper goroutine.
  - `notifyNext()` is called next to `kickReminders()` in `apply` (`planner.go:1048`) and in
    `ApplyRemote` (`remote.go:119`, before the early return for an empty event).
  - `internal/adapter/connectapi/server.go`: a forward loop modelled on `WatchPendingCount`, where
    the zero time leaves `remind_at` unset.
  - `connectapi` server test.
- Reuse: the `pending.go` pattern, `nextReminder()`.
- Unit tests to add:
  - the primed value;
  - no send when the value is unchanged;
  - a slow reader gets the latest value;
  - each change kind: set earlier, clear, complete, undo, consume, remote;
  - a held reminder still reported (with slice 1).
- Acceptance tests to turn green: AC-17 to AC-22.
- Done when: green.
- Depends on: 0 (independent of 1–2)

## Slice 4 — Docs and ADR 0037
- ACs: none (documentation; spec Behavior → Docs)
- Files:
  - `docs/adr/0037-late-reminder-hold.md`. Its contents are in design → Proposed ADRs: the port,
    `UseSyncer`, the trigger, ending the backoff, `HoldMax` as a deadline, the narrow core-logging
    exception, and the composition consequences for Android.
  - The status lines of `docs/adr/0031` and `0035`: "amended by 0037".
  - ADR 0024 line 50 and ADR 0031 line 24: the "row goes" wording.
  - `docs/architecture.md`:
    - the reminders section: consumption as a synced write, the hold, and `WatchNextReminder` in the
      stream list;
    - the core's ports: `Syncer`.
- Before writing, re-check that number 0037 is still free on `origin/mobile` and in the sibling
  worktrees.
- Done when: green (`make check`).
- Depends on: 1, 2, 3

## Acceptance tests (test writer, after slice 0)
They go in `test/acceptance/device-reminders/`, with a `README.md` listing AC-1 to AC-22 and one test
per AC (`// AC-n:`).
- AC-1 to AC-5 use two `NewReplicaWith(..., WithReminderCheck(1ms))` replicas with `Exchange` and no
  syncer. They exercise existing behavior and are expected **green at slice 0**.
- The hold ACs use `FakeSyncer`.
- AC-7, AC-8 and AC-9 also have real `Desktop` + `SyncStack` variants.

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1, AC-2, AC-3, AC-4, AC-5 | 0 (existing behavior, pinned by tests) |
| AC-6, AC-15 | 0 (fresh delivery and unpaired behavior unchanged) — must stay green through 1 |
| AC-9, AC-10, AC-11, AC-12, AC-13, AC-14, AC-16 | 1 (fake syncer); AC-9 offline and AC-11 Desktop variants in 2 |
| AC-7, AC-8 | 1 (fake), 2 (Desktop) |
| AC-17, AC-18, AC-19, AC-20, AC-21, AC-22 | 3 |
