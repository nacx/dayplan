# Design: Reminders across devices (synced consumption, late-reminder hold, WatchNextReminder)
Spec: ./spec.md · Exemplars: reminders (`5d6fa8e`, ADR 0024) for the scheduler, dock-badge
(`WatchPendingCount`, ADR 0016) for the latest-value stream, sync-client (ADR 0035) for the client loop.

## Overview
Consuming a reminder is already a synced `present = 0` write (sync-store, `store.go:333`), and
`ApplyRemote` already re-arms the scheduler (`remote.go:119`). So the cross-device ACs (1–5) need
tests and corrected docs, not new code. The new work:

1. **Late-reminder hold in the core scheduler.**
   - `fireDue` partitions due reminders. A late one on a paired device is **held**: the core asks a
     new core port, `core.Syncer`, for an attempt, and doesn't consume the reminder until that
     attempt finishes or `HoldMax` (10 s) passes on the core `Clock`. Then it re-evaluates.
   - The port is bound after construction with `Service.UseSyncer`. `main` builds the core before the
     sync client, which needs the core as its `Replica`.
2. **The sync client implements `core.Syncer`.**
   - It numbers its passes. `Attempt` returns a channel that closes when a pass numbered after the
     call finishes, with any outcome.
   - `Attempt` also starts a pass at once, ending a backoff wait (a new `attempt` channel in the
     loop, beside `kick`).
3. **`WatchNextReminder`**: a core latest-value stream (ADR 0016), notified wherever the scheduler is
   kicked. It is served as a new server-streaming RPC.
4. **`core.WithLogger`** gives the core a debug logger for the hold's log lines (the core logs
   nothing today).

## Diagrams

Placement: what changes, by layer. Arrows follow the allowed dependency direction (adapters → core;
main wires everything).
```mermaid
flowchart LR
  subgraph api["api/dayplan/v1"]
    proto["planner.proto: WatchNextReminder"]:::changed
  end
  subgraph adapters["internal/adapter"]
    capi["connectapi.Server.WatchNextReminder"]:::new
    sc["syncclient.Client (Paired, Attempt; pass numbering; attempt chan)"]:::changed
    notify["notify (unchanged)"]:::existing
  end
  subgraph core["internal/core"]
    syncer["Syncer port + UseSyncer"]:::new
    sched["reminders.go scheduler: fireDue + hold"]:::changed
    next["next.go: WatchNextReminder / notifyNext"]:::new
    opts["WithLogger, HoldMax"]:::new
    sport["Store port (Apply)"]:::existing
  end
  subgraph store["internal/store/sqlite"]
    st["reminders present=0 (unchanged)"]:::existing
  end
  main["main.go: UseSyncer(syncer), WithLogger"]:::changed
  capi --> next
  proto -.generated.-> capi
  notify --> sched
  sc -.implements.-> syncer
  sc --> core
  sched --> syncer
  sched --> sport
  st -.implements.-> sport
  main --> sc
  main --> core
  classDef new fill:#2b6cb0,color:#fff,stroke:#2b6cb0
  classDef changed fill:#fff,stroke:#2b6cb0,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#555
```
Legend: solid blue = new, dashed = changed, grey = existing.

Interfaces and implementations.
```mermaid
classDiagram
  class Syncer {
    <<interface>>
    +Paired(ctx) bool
    +Attempt(ctx) chan
  }
  class Client {
    +Paired(ctx) bool
    +Attempt(ctx) chan
    +Kick()
    -passStarted() uint64
    -passFinished(n uint64)
    -releaseAll()
  }
  class fakeSyncer {
    +paired bool
    +Finish()
  }
  class Service {
    +UseSyncer(Syncer)
    +WatchNextReminder(ctx) chan time.Time
    -fireDue(ctx) (bool, bool)
    -notifyNext()
    -held map[string]heldReminder
  }
  class Planner {
    <<interface>>
    +WatchNextReminder(ctx) chan time.Time
  }
  Client ..|> Syncer
  fakeSyncer ..|> Syncer
  Service ..|> Planner
  Service --> Syncer
```
`fakeSyncer` is the test double: `internal/core/reminders_test.go` and `harness.FakeSyncer`.

Interaction: the hold, happy path (AC-7) and drop (AC-8).
```mermaid
sequenceDiagram
  participant N as notify (WatchReminders)
  participant S as core scheduler
  participant Y as syncclient.Client
  participant W as sync worker
  S->>S: fireDue: reminder R due, now-at ≥ LateAfter
  S->>Y: Paired(ctx)
  Y-->>S: true
  S->>Y: Attempt(ctx)
  Y-->>S: done chan (waits for pass n > current)
  Note over S: held[R] = {at, since: now, done}
  Y->>W: pass n+1 (push, pull)
  alt A consumed R elsewhere
    W-->>Y: reminder group present=false
    Y->>S: ApplyRemote (kickReminders, notifyNext)
    Y-->>S: pass finished → done closed → kick
    S->>S: fireDue: R no longer active → drop held[R], log "dropped"
  else nothing about R
    Y-->>S: pass finished (ok / offline / error / unauthorized) → done closed → kick
    S->>S: fireDue: R released → consume (apply present=0), log "released synced"
    S->>N: DueReminder{R, Late: true}
  end
  opt no pass finishes
    S->>S: now ≥ since+HoldMax → consume + deliver, log "released timed out"
  end
```

Interaction: `WatchNextReminder`.
```mermaid
sequenceDiagram
  participant C as client (Android adapter / test)
  participant X as connectapi.Server
  participant S as core.Service
  C->>X: WatchNextReminder
  X->>S: WatchNextReminder(ctx)
  S-->>X: primed: nextReminder() or zero
  X-->>C: {remind_at?}
  par a local write
    S->>S: apply → kickReminders, notifyNext
  and a remote write
    S->>S: ApplyRemote → kickReminders, notifyNext
  end
  S-->>X: new value (drain-then-send, only on change)
  X-->>C: {remind_at?}
```

Hold lifecycle of one reminder (per task ID, while the scheduler runs).
```mermaid
stateDiagram-v2
  [*] --> Due: at ≤ now
  Due --> Delivered: fresh, or device unpaired
  Due --> Held: late and paired (Attempt)
  Held --> Delivered: done closed or now ≥ since+HoldMax, still active and due
  Held --> Dropped: inactive (consumed, cleared, task done/deleted elsewhere)
  Held --> Scheduled: moved to a future instant
  Held --> [*]: last watcher leaves (held map cleared, reminder stays stored)
  Scheduled --> Due
  Delivered --> [*]
  Dropped --> [*]
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `Syncer`, `HoldMax`, `WithLogger` | `internal/core/core.go` | new | The port, the cap, the logger option |
| `Service.UseSyncer` | `internal/core/reminders.go` | new | Binds the port after `New` (under `mu`); nil unbinds |
| `fireDue` + `heldReminder` + `releaseHeld` | `internal/core/reminders.go` | changed | The hold; scheduler wait includes the earliest hold deadline; held map cleared when the last watcher leaves |
| `WatchNextReminder`, `notifyNext` | `internal/core/next.go` | new | The latest-value stream, a twin of `pending.go` without a helper goroutine (the value doesn't depend on the clock) |
| `Planner.WatchNextReminder` | `internal/core/core.go` | changed | Port method |
| `apply`, `ApplyRemote` | `internal/core/planner.go:1048`, `remote.go:119` | changed | Call `notifyNext()` next to `kickReminders()` |
| `Client.Paired`, `Client.Attempt`, pass numbering | `internal/adapter/syncclient/attempt.go` (new file), `loop.go`, `client.go` | changed | Implements `core.Syncer` |
| `Server.WatchNextReminder` | `internal/adapter/connectapi/server.go` | new | Forward loop, zero → unset `remind_at` |
| proto | `api/dayplan/v1/planner.proto` | changed | RPC, 2 messages, corrected consumption docs |
| `main.go` | composition | changed | `core.New(..., core.WithLogger(logger))`; `planner.UseSyncer(syncer)` before `ApplicationStarted` |
| harness | `test/acceptance/harness` | changed | `FakeSyncer`; `NewDesktopWith(t, start, coreOpts, opts...)`; `Desktop` binds `UseSyncer` on `newClient` (also after `Restart`); `WatchNextReminder` helper beside the `WatchReminders` one (`helpers.go:449`) |
| docs | ADR 0024, 0031, 0035 (status lines), new 0037, `docs/architecture.md` | changed | Consumption wording; the hold; the core's first outside port beyond Store/Clock; the narrow core-logging exception (the brain's conventions.md "The core does not log" bullet is updated at learn) |

## Interfaces & contracts

```go
// internal/core/core.go

// Syncer is the device's sync client as the reminder scheduler sees it, for the late-reminder
// hold (docs/adr/0037-late-reminder-hold.md). Implementations never block on the network.
type Syncer interface {
	// Paired reports whether the device has a sync pairing (joined to a worker, or the Mac hub).
	// A failed read reports false.
	Paired(ctx context.Context) bool
	// Attempt starts a sync attempt now and returns a channel that is closed once an attempt
	// that started after the call has finished, with any outcome (success, offline, worker
	// error, unauthorized). A cancelled attempt doesn't count, and stopping the client leaves
	// the channel open (the caller's HoldMax applies). It is closed at once, or as soon as it
	// becomes true, only when no attempt can ever follow: unpaired or unauthorized (parked).
	Attempt(ctx context.Context) <-chan struct{}
}
// Lock order: the core calls Paired and Attempt with Service.mu held, and the client's pass
// calls ApplyRemote, which takes Service.mu. Implementations take only a leaf lock, never held
// across a call into the core, and never wait on a pass.

// HoldMax is the longest a late reminder waits for a sync attempt before it is delivered.
const HoldMax = 10 * time.Second

// WithLogger sets the core's logger (debug lines of the late-reminder hold). Nil keeps the
// default, which discards.
func WithLogger(l *slog.Logger) Option

// Planner gains:
	// WatchNextReminder streams the instant of the earliest active reminder, the zero time when
	// there is none: the current value first, then each new value when it changes, because of a
	// local or a remote write or a consumption. A slow reader gets the latest value; the channel
	// is never closed for falling behind, only when ctx ends. An overdue reminder nobody consumed
	// yet (or a held one) keeps its instant, in the past.
	WatchNextReminder(ctx context.Context) <-chan time.Time

// internal/core/reminders.go
// UseSyncer binds the sync client the hold asks (nil: no hold, as on an unpaired device). Main
// calls it once the client exists; the client needs the Service, so it can't be a New option.
func (s *Service) UseSyncer(y Syncer)

// The scheduler's sleep (ARCH-1): wait = min(reminderCheck, earliest *unheld* active reminder −
// now, earliest held since+HoldMax − now). Held reminders are excluded through nextUnheld(), so
// a past-due held reminder never collapses the wait to minWait (1 ms) and spins. WatchNextReminder
// keeps the plain nextReminder(), so held reminders are reported, in the past. Unit test: during
// a hold with no kick, fireDue runs O(1) times before the deadline.
func (s *Service) nextUnheld() (time.Time, bool)

// Each fireDue that holds new late reminders calls Attempt once and starts one wake goroutine:
// select { <-done: lock mu, kickReminders, unlock; <-schedCtx.Done(): return } (ARCH-5), so it
// never outlives the scheduler run (ADR 0016).

type heldReminder struct {
	at    time.Time       // the instant that was held; a different stored instant ends the hold
	since time.Time       // clock time the hold started; released at since+HoldMax
	done  <-chan struct{} // the Attempt it waits for
}
```

```go
// internal/adapter/syncclient: *Client implements core.Syncer.
var _ core.Syncer = (*Client)(nil)

// Paired reads the stored pairing (works before Start, so a launch-time late reminder is held).
func (c *Client) Paired(ctx context.Context) bool
// Attempt registers a waiter for the first pass numbered above the current count and sends on
// c.attempt (buffer 1, never blocks). Closed at once when unpaired or unauthorized.
func (c *Client) Attempt(ctx context.Context) <-chan struct{}
```
Loop rules (in `loop.go`):
- Every pass (`runPass` and `SyncOnce`) takes a number when it starts. When it ends with any
  outcome other than `classCanceled`, it closes every waiter registered below that number.
- `<-c.attempt` acts like `<-c.kick` and also clears `waiting` and stops `retry`, so a pass runs
  now even during a backoff. The backoff delay itself is not reset.
- When the loop parks (unauthorized) or finds the device unpaired, `releaseAll` closes every
  waiter, because no attempt can follow. **Stop doesn't release** (ARCH-2): shutdown runs
  `stopNotify()` before `syncer.Stop()` (`main.go:162-165`), and the core drops a watcher
  asynchronously. A release on Stop could consume a reminder into a channel nobody reads, which
  loses it everywhere. The waiters stay open, and the core's `HoldMax` or the end of its scheduler
  ends the wait. Unit test: Stop doesn't close a waiter.
- The waiter lock (`attempt.go`) is a leaf lock. It is never held across `ApplyRemote`, the store
  or `c.mu`.

## API design
```proto
  // WatchNextReminder streams when the next reminder is due: the instant of the earliest active
  // reminder (one on a live, unfinished task), unset when there is none. It sends the current
  // value first, then each new value whenever it changes: a reminder set (including moved to
  // another time), cleared or consumed, a task completed, reopened, deleted or restored, an undo
  // or redo, or a change from another device. A reminder that is due but not consumed yet (nobody
  // watches WatchReminders, or it waits for a sync) keeps its instant, in the past. A slow reader
  // gets the latest value: the stream is never aborted for falling behind. It ends when the
  // client cancels or the connection closes (e.g. on server shutdown); a client that still wants
  // updates resubscribes. (ADR 0031: an Android device keeps one exact alarm at this instant.)
  rpc WatchNextReminder(WatchNextReminderRequest) returns (stream WatchNextReminderResponse);

// WatchNextReminderRequest opens a next-reminder stream. It has no fields.
message WatchNextReminderRequest {}

// WatchNextReminderResponse is one value of the next reminder.
message WatchNextReminderResponse {
  // remind_at is when the earliest active reminder is due, to the minute; unset when there is none.
  google.protobuf.Timestamp remind_at = 1;
}
```
- Placed after `WatchReminders` in the service. Messages are appended after `DueReminder`.
- No `google.api.http` binding, like the other streams. No validation: the request is empty.

| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| WatchNextReminder | none (Connect stream) | none (ends with ctx) | local API, as every planner RPC |

Doc fixes in the proto:
- `WatchReminders` (L372-379): "the task's reminder is removed" becomes "the reminder is consumed: a
  synced write, so other devices learn it and never show it". The comment also gains the hold
  (API-1): "On a device with a sync pairing, a reminder found a minute or more late is held until a
  sync attempt that started after it finishes, or 10 seconds pass. It is then sent marked late,
  never sent if another device consumed or cleared it or its task was finished or deleted, or sent
  at its new time if it was moved later. Fresh reminders are never held." "Reminders that came due
  while nobody watched are sent when the first watcher arrives" gains "(subject to the hold above)".
- `Task.remind_at` (L524-526): "removed once delivered" becomes "unset once delivered (consumed)".

Compatibility: additive. `make breaking BREAKING_BASE=origin/mobile` is expected to be clean (checked by the API critique on a scratch copy: lint, format and breaking all clean).

## Data model & migrations
None. Consumption already writes `present = 0`, and the hold is in memory: it ends when the last
watcher leaves (spec AC-16).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Synced consumption, remote cancel or move | **reuse** | `fireDue` apply, `Store.Apply` tombstone, `ApplyRemote` → `kickReminders` | Already built by sync-store and apply-remote; covered by tests only |
| Latest-value stream | **reuse pattern** | `pending.go` (`WatchPendingCount`, `notifyPending`) | A twin in `next.go`. Not extracted into a generic `latest[T]`: the two have different lifetimes (pending owns a day-watcher goroutine), and two copies of about 40 lines don't justify a generic yet. Noted in Risks |
| Earliest active reminder | **reuse** | `nextReminder()` (`reminders.go:233`) | Exactly the value |
| Scheduler sleep | **reuse** | `waitFor`; the deadline joins `min(...)` in the loop | `waitFor` is the one sleep (abstractions.md) |
| Waking on an attempt | **reuse** | `kickReminders` from a goroutine per hold batch, ending with `done` or the scheduler's `schedCtx` | Wakes the loop without a second wake channel; never outlives the run (ADR 0016) |
| Starting a pass now | **extend** | `syncclient` loop: `attempt` channel beside `kick` | `Kick` can't end a backoff wait |
| Pass-finished signal | **new** | pass numbering + waiters in `syncclient/attempt.go` | Stored progress can't tell "an attempt finished" (cancelled and repeated failures leave no trace) |
| Sync seen from the core | **new** | `core.Syncer` port | Crosses the core ↔ adapter boundary; two implementations (client, fakes) |
| Core logging | **new** | `core.WithLogger` | The spec's observability lines are decided in the core |
| Stream in tests | **reuse/extend** | harness `WatchReminders` helper (`helpers.go:449`) | Same shape for `WatchNextReminder` |

## Architecture compliance
| Rule | How |
|---|---|
| core never imports adapters | `core.Syncer` is declared in core and implemented by `syncclient`; main binds it |
| Plain types at boundaries | `time.Time` (zero = none) in the core; proto only in connectapi |
| Add an interface only at a plausible seam | Sync transport is a seam with a real impl and fakes |
| ADR 0016: background work only while watched | The hold lives in the scheduler, which runs only while `WatchReminders` is watched. `WatchNextReminder` has no goroutine |
| `waitFor` is the one sleep | The loop's `min` takes the earliest **unheld** reminder and the earliest hold deadline (`nextUnheld`), so a held past-due reminder never spins at `minWait`. An attempt wakes the loop through `kickReminders` |
| Sync client: one loop, one backoff (learning) | `attempt` is another loop input. The backoff schedule (`back.delay()`) is unchanged; only the current wait ends |
| syncclient depguard: core, domain, sync API | `Paired`/`Attempt` use only its own store port and `core` |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1–5 | `fireDue`, `Store.Apply`, `ApplyRemote` | acceptance (two replicas + `Exchange`, no syncer) |
| AC-6, 9, 10, 11, 12, 13, 14, 15, 16 | `fireDue` hold + `Syncer` | acceptance with `harness.FakeSyncer` (`Finish()` closes the waiting attempt; `Exchange` before it for news) + core unit tests |
| AC-7, AC-8 | the same plus `syncclient` | acceptance, twice: with the fake, and with a real `Desktop` + `SyncStack` (wiring: `Paired` before `Start`, `Attempt` kicks a pass, A's consumption dropped) |
| AC-11 | `syncclient` pass numbering | syncclient unit test (a pass in flight doesn't release) + acceptance with the fake |
| AC-9 (offline) | `syncclient` | acceptance on a `Desktop` with `Proxy().Cut()`: the failed pass releases; unit test: `attempt` ends a backoff wait |
| AC-17–22 | `next.go`, `connectapi` | acceptance through the generated client; core unit (`next_test.go`) |
| Observability | `fireDue` log calls | core unit test reading a debug buffer |

## Security considerations
- No new input surface: the request is empty.
- Log lines carry task IDs, never titles (spec).
- `Attempt` can't be triggered from outside: it is an in-process port. At most one pass is queued (a
  buffer-1 channel), so a burst of late reminders can't hammer the worker.

## Alternatives considered
### Hold until the first sync since launch (the ADR's literal wording) — rejected
It misses Mac sleep/wake (settled, spec).
### The core reads `SyncProgress` through `core.Store` — rejected
Persisted progress doesn't record cancelled passes or repeated failures, and it can't tell "an
attempt started after the hold". It would also make the core poll.
### `core.WithSyncer(Syncer)` as a New option with a late-binding shim in main — rejected
It needs a mutable forwarder type in main and in the harness. `UseSyncer` says what happens.
### The hold in `notify` (shell side) — rejected
Android's receiver (feature 12) would duplicate it, and the spec requires testing it through the
API (ADR 0024). Consumption has to wait too, so it belongs where consumption happens.
### A generic `latest[T]` extracted from `pending.go` — deferred
See Risks.

## Risks & open points
- **Ending the backoff on `attempt`.** A late reminder makes the client try at once, even within a
  backoff. This is bounded: only a new hold calls `Attempt`, about once per late batch. Offline, the
  pass fails fast and releases the hold (AC-9).
- **Batch semantics.** A late reminder found while an earlier batch is held starts its own `Attempt`
  and deadline, per AC-11. Each `fireDue` that finds new late reminders makes one `Attempt` call
  for them.
- **Clock.** The 10 s cap is a deadline on the core `Clock`, checked on every wake. In production
  the loop wakes at the deadline (`min` with `since+HoldMax-now`; held reminders are excluded from
  the next-reminder term, ARCH-1). In tests the 1 ms reminder check
  plus `Set` drives it, as in today's delivery tests.
- **Twin streams.** `next.go` and `pending.go` are about 40 lines each. Extract when a third
  latest-value stream arrives.
- **No unary `GetNextReminder`** (API-6). The pending count has `GetPendingCount` beside its stream, but no AC needs a one-shot read. Candidate for feature 12 (an Android boot/alarm receiver), as `GET /v1/nextReminder` with `NO_SIDE_EFFECTS`.
- `Service.UseSyncer` is a second wiring style next to Options, so ADR 0037 records why.

## Proposed ADRs
- **`docs/adr/0037-late-reminder-hold.md`**: the hold mechanism.
  - The core `Syncer` port, bound with `UseSyncer`. It is the core's first outside port beyond
    Store and Clock.
  - The trigger is an attempt that started after the hold.
  - `Attempt` ends a backoff wait.
  - `HoldMax` is a deadline on the core `Clock`.
  - `WithLogger`: it **amends the "the core does not log" convention** narrowly. Only the
    reminder scheduler logs, at Debug. The logger is injected and discards by default, and the lines
    carry no titles (ARCH-4).
  - Consequences (ARCH-7): every composition with a sync client binds `UseSyncer` (Mac `main`,
    Android in feature 12). A short-lived watcher (the Android receiver) watches for up to `HoldMax`,
    or re-arms only after a delay, because a held reminder keeps `WatchNextReminder` in the past.
  - It refines 0031 and amends 0035 (the loop gains `attempt`). Add "amended by 0037" to the
    status lines of 0031 and 0035.
- Number claim: **0037**. The highest on `mobile` and on every branch and worktree is 0036. No
  in-flight design claims 0037 (checked at the design gate).
