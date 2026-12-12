# Design: Dock badge with pending tasks; close keeps the app running
Spec: ./spec.md · Exemplar feature: today-list `CompleteTask` (domain → core → adapter → acceptance, commit `04bd229`) and the `Subscribe`/`WatchChanges` stream.

## Overview
- **Domain** gets one pure rule, `Task.Pending(today)`: top-level, not done, planned for today or
  earlier.
- **Core** gets two `Planner` methods. `PendingCount` returns the count for the clock's current day.
  `WatchPendingCount` streams the current count and then every new value. Counts are recomputed
  after each published change (commands, undo, redo) and on a day check: a timer to the next local
  midnight, capped by a periodic check (default 30 s, the same cadence as the UI's `Today`). The
  periodic check also covers sleep/wake and wall-clock changes (not time-zone changes, see Risks). The day watcher runs only while
  someone watches, so the core still needs no lifecycle API.
- **API** gets two additive RPCs, `GetPendingCount` (unary, `GET /v1/pendingCount`) and
  `WatchPendingCount` (server stream). `WatchChanges` is not touched, so its revision semantics and
  the UI store stay as they are. This also keeps the conflict surface with `drag-reorder` small.
- **Shell:** a new Wails-free adapter, `internal/adapter/dockbadge`, watches the count through
  `core.Planner` and drives a small `Badge` port. `main.go` implements the port with Wails'
  `dock.DockService`. `main.go` also hides the window on close (unless quitting), refocuses it on
  Dock reopen, and stops terminating after the last window closes.

## Diagrams

Placement. Legend: new = solid green, changed = dashed orange, existing = grey.
```mermaid
flowchart LR
  subgraph Domain["internal/domain"]
    TP["Task.Pending(today)"]:::new
    T["Task / Day"]:::existing
  end
  subgraph Core["internal/core"]
    P["Planner: PendingCount / WatchPendingCount"]:::changed
    S["Service: publish → notifyPending, dayWatcher"]:::changed
    C["Clock"]:::existing
  end
  subgraph Adapters["internal/adapter"]
    CA["connectapi: GetPendingCount / WatchPendingCount"]:::changed
    DB["dockbadge.Run + Badge port"]:::new
  end
  subgraph Contract["api/dayplan/v1"]
    PR["planner.proto: 2 RPCs + 4 messages"]:::changed
  end
  subgraph Shell["main.go (Wails)"]
    M["wiring, WindowClosing hook, quitting flag, reopen focus"]:::changed
    WD["wailsBadge → dock.DockService"]:::new
  end
  S --> TP
  S --> C
  P --> S
  CA --> P
  CA --> PR
  M -. WatchPendingCount channel .-> DB
  M --> P
  M --> DB
  M --> CA
  WD -.implements.-> DB
  classDef new fill:#d4f4dd,stroke:#1a7f37,stroke-width:2px
  classDef changed fill:#fff4e0,stroke:#d97706,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999
```

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +PendingCount(ctx) (int, error)
    +WatchPendingCount(ctx) chan~int~
  }
  class Service {
    -pendingSubs map~chan int~
    -pending int
    -pendingDay domain.Day
    -dayCheck time.Duration
    -notifyPending()
    -watchDay(ctx)
  }
  class Option {
    <<func type>>
  }
  class Badge {
    <<interface>>
    +Set(label string) error
    +Remove() error
  }
  class wailsBadge
  class fakeBadge
  class Server
  Service ..|> Planner
  Option --> Service : configures
  wailsBadge ..|> Badge
  fakeBadge ..|> Badge
  Server --> Planner : uses
  class dockbadge_Run {
    +Run(ctx, counts chan~int~, Badge, *slog.Logger)
  }
  dockbadge_Run ..> Planner : counts from WatchPendingCount (passed by main)
  dockbadge_Run --> Badge : Set/Remove
```

Happy path: a command changes the count (AC-3, AC-6).
```mermaid
sequenceDiagram
  participant UI as UI (Connect client)
  participant API as connectapi.Server
  participant S as core.Service
  participant DB as dockbadge.Run
  participant B as wailsBadge
  UI->>API: CompleteTask
  API->>S: CompleteTask(cmd)
  S->>S: apply → publish(ChangeEvent)
  S->>S: notifyPending, count tasks where Task.Pending(today)
  alt count changed
    par to every pending watcher (latest value, never dropped)
      S-->>DB: n on WatchPendingCount channel
      S-->>API: n → WatchPendingCountResponse{count}
    end
    alt n > 0
      DB->>B: Set("n")
    else n == 0
      DB->>B: Remove()
    end
  else unchanged
    S->>S: send nothing
  end
  S-->>API: Result
```

Failure and midnight paths (AC-4, badge errors).
```mermaid
sequenceDiagram
  participant W as Service.watchDay
  participant C as Clock
  participant S as Service
  participant DB as dockbadge.Run
  participant B as wailsBadge
  loop while ≥1 pending watcher
    W->>C: Now()
    W->>W: sleep min(until next local midnight, dayCheck)
    W->>S: under mu, if DayOf(Now) != pendingDay then notifyPending
  end
  S-->>DB: new count
  DB->>B: Set(label)
  alt Set fails (e.g. Dock refuses)
    B-->>DB: error
    DB->>DB: log Warn, next value retries
  end
```

Close, reopen and quit (AC-7, AC-8, AC-9).
```mermaid
sequenceDiagram
  actor U as User
  participant A as Wails app
  participant H as WindowClosing hook (main.go)
  participant Win as window
  U->>A: red button / Cmd+W
  A->>H: WindowClosing
  alt quitting == false
    H->>Win: Hide()
    H->>H: closed = true, e.Cancel()
  else quitting
    H->>H: let Wails close it
  end
  U->>A: click Dock icon
  A->>Win: Show() (Wails' ApplicationShouldHandleReopen default)
  A->>Win: Focus() (our listener)
  U->>A: Cmd+Q / Quit
  A->>A: OnShutdown → quitting = true
  A->>Win: Close() → hook lets it close → process exits
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `Task.Pending(today Day) bool` | `internal/domain/task.go` | new | The pending rule (spec Behavior 1–4) |
| `Planner.PendingCount`, `Planner.WatchPendingCount` | `internal/core/core.go` | changed | API of the count |
| `Option`, `WithDayCheck` | `internal/core/core.go` | new | Variadic `core.New` option: day-check interval (tests use ms) |
| `Service.notifyPending`, `watchDay`, pending fields | `internal/core/pending.go` (new file) | new | Recount, latest-value fan-out, day watcher started/stopped with watchers |
| `Service.publish` | `internal/core/planner.go` | changed | Calls `notifyPending()` after fan-out |
| `GetPendingCount`, `WatchPendingCount` RPCs and messages | `api/dayplan/v1/planner.proto` + `make gen` | changed | Contract |
| `Server.GetPendingCount`, `Server.WatchPendingCount` | `internal/adapter/connectapi/server.go` | changed | Mapping (no new error codes) |
| `dockbadge.Badge`, `dockbadge.Run`, `Label` | `internal/adapter/dockbadge` (new) | new | Count → badge label; logs and continues on errors |
| `wailsBadge`, close hook, quitting flag, reopen focus, fallback guard | `main.go` | changed | Wails shell only |
| `harness.SettableClock`, `harness.NewClientWith` | `test/acceptance/harness` | changed | A movable clock and a short day check for AC-4 |

## Interfaces & contracts
```go
// internal/domain/task.go

// Pending reports whether t counts as pending work on today: a top-level task that isn't done,
// planned for today or an earlier day (carried over).
func (t Task) Pending(today Day) bool {
	return t.ParentID == "" && !t.Done() && !t.Day.After(today)
}
```
Snooze is not considered: it was removed from the product (settled 2026-12-02; #9 removes the field).
```go
// internal/core/core.go: added to Planner

	// PendingCount returns the number of pending tasks on the clock's current day
	// (see domain.Task.Pending).
	PendingCount(ctx context.Context) (int, error)
	// WatchPendingCount streams the pending count: the current value first, then each new value
	// whenever it changes, after a change is applied or when the local day rolls over. A slow
	// reader is never dropped: it gets the latest value. The channel is closed when ctx is done.
	WatchPendingCount(ctx context.Context) <-chan int

// Option configures a Service.
type Option func(*Service)

// DefaultDayCheck is how often the day is re-checked while the pending count is watched, on
// top of the timer to the next local midnight (catches sleep/wake and wall-clock changes).
const DefaultDayCheck = 30 * time.Second

// WithDayCheck sets the day-check interval (d > 0).
func WithDayCheck(d time.Duration) Option

// New gains a variadic options parameter, so existing callers don't change.
func New(ctx context.Context, store Store, clock Clock, opts ...Option) (*Service, error)
```
Service internals (`internal/core/pending.go`), all under `mu`:
- Fields: `pendingSubs map[chan int]struct{}`, `pending int`, `pendingDay domain.Day`,
  `dayCheck time.Duration`, `stopDay context.CancelFunc`.
- `countPending(today) int`: a loop over `s.tasks` calling `Task.Pending`.
- `notifyPending()`: with no watchers it returns at once (zero cost for the plain app paths). It
  sets `today := DayOf(clock.Now())`, recounts, always stores `pendingDay = today` (so a
  same-count rollover doesn't re-trigger the day check), and if the count differs from
  `pending` it stores the new count and sends it to every watcher with **latest-value** semantics. Each
  channel has buffer 1: if it is full, drain it, then send. It never blocks and never drops a
  watcher. A day change with the same count sends nothing.
- `WatchPendingCount`: under `mu`, on **every** registration (not only the first), recounts for
  `DayOf(clock.Now())`, stores `pending` and `pendingDay`, then registers the channel and primes
  it with that count, and starts `watchDay` if it is the first watcher. `pending` goes stale while
  nobody watches (`notifyPending` returns early then), so it must never be used as a baseline
  without this recount. A core unit test covers "watch, unwatch, change, watch again, change
  back". On `ctx.Done()` it unregisters and closes the channel,
  and stops `watchDay` when the last watcher leaves.
- `watchDay(ctx)`: loops with `time.NewTimer(min(untilNextLocalMidnight(clock.Now()), dayCheck))`
  (at least 1 ms). On each fire it takes `mu` and, if `DayOf(clock.Now()) != pendingDay`, calls
  `notifyPending()`. `untilNextLocalMidnight` uses `time.Date(y, m, d+1, 0, 0, 0, 0, loc)`, which
  is DST-safe. With a fake clock the cap makes the loop act as a periodic check, which is what the
  tests rely on.
- `publish` calls `s.notifyPending()` after its fan-out. Every command, undo and redo already goes
  through it.
```go
// internal/adapter/dockbadge/dockbadge.go  (stdlib only; Wails-free; tests feed a plain channel)

// Badge is the app icon's badge, implemented by the shell.
type Badge interface {
	Set(label string) error
	Remove() error
}

// Label returns the badge text for a pending count: "" (no badge) for 0 or less, else the
// exact decimal number.
func Label(n int) string

// Run keeps badge in sync with the pending counts read from counts (the channel returned by
// core.Planner.WatchPendingCount) until counts is closed or ctx is done. A failing Set/Remove
// is logged at Warn and retried on the next value.
func Run(ctx context.Context, counts <-chan int, badge Badge, log *slog.Logger)
```
```go
// main.go (sketch)
var quitting atomic.Bool
app := application.New(application.Options{ /* … */
	Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
	OnShutdown: func() { quitting.Store(true) }, // runs before cleanup closes windows
})
var closed atomic.Bool
window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
	if quitting.Load() { return }
	closed.Store(true); window.Hide(); e.Cancel()
})
app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) { window.Show(); window.Focus() })
app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
	go dockbadge.Run(badgeCtx, planner.WatchPendingCount(badgeCtx), wailsBadge{dock.New()}, logger) // off the main thread: SetBadge dispatch_syncs to main
})
time.AfterFunc(showFallback, func() { if !closed.Load() { window.Show() } })
```
`wailsBadge` adapts `*dock.DockService` (`SetBadge`, `RemoveBadge`). It is used from Go only and
is **not** registered in `Options.Services`, so no frontend bindings are exposed. Wails' `SetBadge("")`
would draw a dot, but `Run` never passes `""`: it calls `Remove` for 0. `badgeCtx` is cancelled in
`OnShutdown`.

## API design
```proto
  // GetPendingCount returns the number of pending tasks today: top-level tasks that aren't
  // done, planned for today or an earlier day (carried over).
  // "Today" is the local day of the machine running the core.
  // Errors: none in normal operation.
  rpc GetPendingCount(GetPendingCountRequest) returns (GetPendingCountResponse) {
    option idempotency_level = NO_SIDE_EFFECTS;
    option (google.api.http) = {get: "/v1/pendingCount"};
  }

  // WatchPendingCount streams the pending count (see GetPendingCount): the current value first,
  // then each new value whenever it changes, because of any client's change or because the
  // local day rolled over. A rollover that doesn't change the count sends nothing. A slow
  // reader gets the latest value: the stream is never aborted for falling behind, and ends only
  // when the client cancels or the server shuts down.
  rpc WatchPendingCount(WatchPendingCountRequest) returns (stream WatchPendingCountResponse);

// GetPendingCountRequest asks for the current pending count. It has no fields.
message GetPendingCountRequest {}

// GetPendingCountResponse carries the pending count.
message GetPendingCountResponse {
  // Count is the number of pending tasks today; 0 when there are none, never negative.
  int32 count = 1;
}

// WatchPendingCountRequest opens a pending-count stream. It has no fields.
message WatchPendingCountRequest {}

// WatchPendingCountResponse is one value of the pending count.
message WatchPendingCountResponse {
  // Count is the number of pending tasks today; 0 when there are none, never negative.
  int32 count = 1;
}
```
| RPC | HTTP | Errors | Permission |
|-----|------|--------|------------|
| `GetPendingCount` | `GET /v1/pendingCount` | none expected; `INTERNAL` on a bug | local, same as every RPC |
| `WatchPendingCount` | none (streaming, like `WatchChanges`) | stream ends cleanly when the client cancels | local |

Path style: `/v1/pendingCount` is the first multi-word segment; it follows AIP-122 lowerCamelCase
(recorded as a learning candidate for conventions). The day the count refers to is not on the wire
yet (API-4, deferred): today's only consumers share the core's machine, and adding
`google.type.Date day` later is non-breaking.

Compatibility: only additions, so `buf breaking` is expected to be clean. No request fields means
nothing to validate. Every element has a doc comment (buf `COMMENTS` lint). New RPCs go after
`WatchChanges` and new messages at the end of the file, to keep the diff against `drag-reorder`
in separate hunks.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Carry-over "planned today or earlier, unfinished" | reuse (logic), new method | `domain.Task` (`Done`, `Day.After`) next to `InRange` (`task.go:78`) | `InRange(today,today)` also admits tasks completed today, which must not count, so `Pending` is its own rule built from the same primitives |
| Today from the clock | reuse | `core.Clock` + `domain.DayOf` | As every core day rule does |
| Change fan-out | extend | `Service.publish` (`planner.go:400`) calls `notifyPending` | Every command, undo and redo already passes there |
| Stream to clients | new (sibling) | `connectapi.WatchPendingCount` mirrors `WatchChanges` (`server.go:182`) | Different semantics (latest value, no revision); see Alternatives |
| Midnight detection | new (Go) | `Service.watchDay` | Go had no timer. It mirrors the UI's `Today` (timer + 30 s check) but can't share TS code. Not an extraction: the languages differ |
| Settable test clock | extend | `harness.SettableClock` | Like the e2e `testClock` (`test/e2e/server/server.go:233`). The e2e package can't import the acceptance harness cleanly, so it isn't migrated now. Noted as a candidate for a shared `internal/testutil` |
| Dock badge | reuse | Wails `pkg/services/dock` `DockService.SetBadge/RemoveBadge` | Native and maintained |
| Reopen from Dock | reuse | Wails' built-in `ApplicationShouldHandleReopen` → show hidden windows (`events_common_darwin.go:26`) | Adds only `Focus` |

No **Extract** in this design.

## Architecture compliance
| Rule | How this design honors it |
|------|---------------------------|
| domain imports nothing | `Task.Pending` uses only `Day`/`Task` |
| core imports no adapters/Wails/API | Count, watcher and timer use `Clock`, `domain` and stdlib only |
| Adapters use only `core.Planner`; no Wails | `dockbadge` imports only the stdlib (it receives the count channel from `main.go`). depguard's adapter rule (`.golangci.yml:57-70`) already covers `internal/adapter/**`, so a Wails import there fails lint |
| Only `main.go` imports Wails | `wailsBadge`, hooks and events live in `main.go` |
| Behaviour in the headless core (tenet 13) | The count and its timing are core. The shell only renders a label |
| Plain types at boundaries | `int` from core, `int32` on the wire (like `postpone_count`), `string` label to the port |
| Interfaces only at real seams | `Badge` is the shell seam (Wails vs a fake in tests, Linux stub later). `Option` is a function, not an interface |
| Reads never touch disk (ADR 0009) | The count is computed from the in-memory graph |

## AC → component map
| AC | Components | Test level |
|----|------------|------------|
| AC-1 count | `Task.Pending`, `Service.PendingCount`, `GetPendingCount` | domain table test + acceptance |
| AC-2 zero | same | acceptance |
| AC-3 notified on change | `publish` → `notifyPending`, `WatchPendingCount` | acceptance (add/complete/uncomplete/delete/undo/redo; each value equals a fresh `GetPendingCount`) + core unit |
| AC-4 midnight | `watchDay`, `WithDayCheck`, `harness.SettableClock` | acceptance (client built with a settable clock and a ms day check; the clock moves past midnight with no command) + core unit |
| ~~AC-5~~ | withdrawn (snooze removed) | — |
| AC-6 badge | `dockbadge.Run`/`Label` with `fakeBadge` + `wailsBadge` | unit (`dockbadge_test.go`: 0 → Remove, n → "n", error logged then retried) + manual check of the installed app |
| AC-7 close hides | `main.go` hook, `closed` guard on the fallback | manual on the installed app (Wails native paths can't run under `go test`) |
| AC-8 reopen as left | Wails reopen + `Focus` (the webview stays alive, so UI state persists) | manual on the installed app |
| AC-9 only Cmd+Q quits | `quitting` flag set in `OnShutdown` | manual on the installed app |

The manual checks for AC-6 to AC-9 are written up as a checklist in
`test/acceptance/dock-badge/README.md` ("tested: manual, installed app"), and they are run before
done, as the brain requires.

## Security considerations
Two read-only RPCs with no input, on the existing in-process transport (no TCP port, ADR 0004).
The count reveals nothing that `GetSnapshot` doesn't. Each stream holds one buffered channel per
watcher, and watchers are removed on cancel, so nothing grows without bound. No new dependency:
the Wails dock package is part of the already-pinned module.

## Alternatives considered
### Add `pending_count` to `WatchChangesResponse` — rejected
A midnight update has no task change, so it would need either a revision bump for an empty event or
a non-monotonic message type. That changes the contract the UI store relies on
(`tasks.svelte.ts` reconcile and resync by revision), and it makes every UI client parse a field it
doesn't use. It is also the file area `drag-reorder` is most likely to touch.
### Shell polls `PendingCount` every few seconds — rejected
Wasteful, it lags the "immediately" in the spec, and it moves timing behaviour out of the core.
### Shell goes through the Connect client in-process instead of `core.Planner` — rejected
`main.go` is the composition root and already holds `planner`. An adapter on `core.Planner` is how
`connectapi` itself works. The badge is not a remote consumer.
### Day watcher always on (started in `New`) — rejected
It would need a `Close`/lifecycle on `Service` that nothing else needs, and goroutines in every
test. Starting with the first watcher keeps `New` side-effect free.
### UI computes the count and sets the badge through the Wails runtime — rejected
It breaks tenet 13 and stops when WebKit throttles a hidden window.

## Risks & open points
- **Wails quit ordering.** `OnShutdown` runs before `cleanup` closes windows
  (`application.go:960-981`, v3.1.0), so the hook lets the close through. If a future Wails
  version reorders this, quit would leave the process alive. The manual AC-9 check catches it.
- **`SetBadge` uses `dispatch_sync` to the main queue.** It is only called from the `Run` goroutine
  started after `ApplicationStarted`, never from the main thread.
- **Cost:** `notifyPending` is O(tasks) per published change while someone watches, about tens of
  µs at 10k tasks. A `BenchmarkPublishWithPendingWatcher` guards the tenet-9 budget.
- **Badge and list grace period** briefly disagree, as the spec says.
- **Time-zone changes while running are not seen by the core:** Go loads `time.Local` once per
  process, so after a system time-zone change the badge's day can differ from the UI's (JS `Date`)
  until restart. Not required by the spec; recorded as a known limitation in the ADR.
- **The day-check cap is 30 s,** so after waking from sleep the badge may lag up to 30 s; the spec
  allows this ("short periodic check").

## Proposed ADRs
- **ADR NNNN "Pending count and background lifetime"** (number re-checked when written; it is 0016
  if `drag-reorder` hasn't taken it). It records: the core owns a day watcher (its first
  background goroutine), started only by watchers; latest-value streams for derived values,
  separate from the revisioned change stream; the `dockbadge.Badge` port as an OS-integration
  output seam that keeps Wails in `main.go`; the window close hides while only Quit exits; and
  the time-zone limitation.
- Slice 0 also updates `docs/architecture.md`: an `internal/adapter/dockbadge` row in the layer
  table, and `WatchPendingCount` and `Badge` rows in the seams table.
  Per the repo convention it is committed in `docs/adr/` during build (slice 0), not in
  `BRAIN/decisions/`.
