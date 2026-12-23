# Architecture

dayplan is a macOS desktop app (Linux later) made of a **headless Go core** and a **Svelte UI**
that talks to it through a **Protobuf/Connect API**. The window is a Wails shell. An Android app
runs the same core on the phone, bound with gomobile, behind the same API in process
([ADR 0028](adr/0028-android-shell.md), [0038](adr/0038-android-composition-and-build.md)). The design
follows [tenets.md](tenets.md); the decisions behind it are in [adr/](adr/). How devices sync
and find each other is explained in [sync.md](sync.md).

## Layers

```
 Svelte UI (ui/) ── generated Connect client (protobuf-es), binary protobuf ──┐
                                                                             ▼
 Wails window ── asset server middleware (in-process, no TCP port) ──────────┐
                                                                             ▼
 internal/adapter/connectapi   implements the generated PlannerServiceHandler;
        │                      maps API types <-> core types; streams changes
        ▼
 internal/core   core.Planner: queries + commands + Subscribe(ChangeEvent)
        │        in-memory task graph, single writer, write-through to Store
        ├──────────────────────┬────────────────────┐
        ▼                      ▼                    ▼
 internal/domain (pure domain)  core.Store          core.Clock
                               └ internal/store/sqlite
```

| Package | Role | May import |
|---|---|---|
| `api/` (own Go module) | The contract: `dayplan/v1/*.proto` (planner) and `dayplan/sync/v1/*.proto` (sync, [ADR 0030](adr/0030-sync-transport-and-pairing.md)), buf config, generated Go and OpenAPI. Importable by other projects without the app | protobuf, connect |
| `internal/domain` | Pure domain: `Task`, `Day`, `Priority`, `Phase`, ranks, recurrence rules and `Series`. No I/O | stdlib |
| `internal/core` | The application. Defines `Planner` (what consumers use) and the `Store`, `Clock` and `Syncer` seams it needs | `domain` |
| `internal/store/sqlite` | `core.Store` on SQLite; with `internal/sqlitedb`, the only importer of the driver | `core`, `domain`, `sqlitedb` |
| `internal/sqlitedb` | Opens SQLite (pragmas, one connection, IMMEDIATE transactions) and applies embedded numbered migrations, for the store and the sync worker ([ADR 0034](adr/0034-sync-worker.md)) | stdlib, the driver |
| `internal/adapter/connectapi` | `core.Planner` as the Connect API; the only importer of the generated planner API | `core`, `domain`, `api` |
| `internal/syncworker` | The sync relay ([ADR 0030](adr/0030-sync-transport-and-pairing.md), [ADR 0034](adr/0034-sync-worker.md)): stores records and hands them out, never merging or reading them; devices, pairing, TLS and the `SyncService` handler, with a plain-type Go API for hosts | `domain`, `sqlitedb`, the sync API (never `core`, stores, adapters or the planner API) |
| `internal/adapter/dockbadge` | Keeps the app icon's badge in sync with the pending count; drives the `Badge` port that `main.go` implements over Wails ([ADR 0016](adr/0016-pending-count-and-background-lifetime.md)) | stdlib (it gets the count channel from `main.go`) |
| `internal/adapter/notify` | Delivers due reminders as OS notifications, withdraws them when their task is completed or deleted, and turns Snooze answers into `SetReminder`; drives the `Notifier` port that `main.go` implements over Wails ([ADR 0024](adr/0024-reminders-and-notifications.md)) | stdlib, `core`, `domain` (no Wails, stores, API or other adapters) |
| `internal/adapter/syncclient` | The sync client ([ADR 0035](adr/0035-sync-client.md)): pushes the replica's outbox to a worker and pulls other devices' records into `ApplyRemote`, through the `Replica` port (the core) and its own `Store`/`Pairings` storage ports (the store, wired by `main`); also the `dayplan sync` commands | stdlib, `core`, `domain`, the generated sync API |
| `internal/adapter/syncctl` | The app's sync control ([ADR 0036](adr/0036-hub-mode-and-sync-control.md)): the sync role (off, hub, joined) and every command of the sync panel, served as `dayplan.v1.SyncControlService` to the local UI only (the webview; the Android app in process, [ADR 0038](adr/0038-android-composition-and-build.md)). Composes `syncclient` and `synchub`; reaches storage through its `Settings` port (the store) and the network, names, mDNS browsing and hub opening through ports `main` adapts | stdlib, `core`, `domain`, `syncclient`, `synchub`, `synclink`, the generated planner API (no other adapter, the worker, stores, the driver or Wails) |
| `internal/synchub` | The hub host: the sync worker inside the app, served on a port it can move and advertised while it listens; exports plain types only | `syncworker`, `synclink` (never `core`, stores, adapters or the planner API) |
| `internal/synclink` | The pairing link (the QR code's content) and a hub's address list, shared by the app, `cmd/dayplan-sync` and the Android core | stdlib only |
| `internal/adapter/mdns` | Advertises and finds workers through the system's mDNS responder (`dns_sd`, cgo, darwin only) and reads the Mac's names; `main` adapts it to the hub's and the sync control's ports | stdlib only |
| `cmd/dayplan-sync` | The standalone sync worker: serves `internal/syncworker` over TLS, prints a setup link while no device is paired, and manages its devices from the command line | `syncworker`, `synclink` |
| `mobile/bridge` | The Android composition root ([ADR 0028](adr/0028-android-shell.md), [0038](adr/0038-android-composition-and-build.md)), bound with gomobile into the app's AAR: sets the process time zone from the device's ([ADR 0039](adr/0039-android-day-views-and-zone.md)), wires the store, the core, the planner handler, the sync client (with `UseSyncer`) and the sync control with phone ports, and serves them through `Call`/`StartStream`; `StartSync`/`StopSync`/`SyncOnce`/`SyncNow` (one pass under a deadline, [ADR 0040](adr/0040-android-sync-triggers-and-discovery.md)), `ParseLink`, `SnoozeAt` (Go's snooze rule for the phone's notification actions, [ADR 0042](adr/0042-android-reminder-delivery.md)), `Close`, and the Kotlin-implemented `LogSink` and `NsdDiscoverer` (the sync client's discovery) | everything `main.go` may import except Wails, `mdns`, `dockbadge`, `notify`, `apphttp`, `synchub` and `syncworker` |
| `main.go` | Composition root of the desktop app: with `mobile/bridge`, the only place that wires implementations, and the only importer of Wails. Platform code beyond Wails' API lives beside it in package main (`bundle_darwin.go`; `appearance_darwin.go` sets the window's `NSAppearance`, [ADR 0027](adr/0027-theme-choice.md)); the only other cgo is the darwin-only `internal/adapter/mdns` ([ADR 0036](adr/0036-hub-mode-and-sync-control.md)) | everything |
| `ui/` | Svelte 5 UI. Reaches the core only through `ui/src/lib/api/client.ts`, and sync only through `ui/src/lib/api/sync.ts` | generated TS in `ui/src/gen` |

The rules in the last column are enforced by `depguard` in [`.golangci.yml`](../.golangci.yml).

The UI uses the Wails runtime only for shell concerns: the window, opening URLs
([ADR 0023](adr/0023-markdown-notes-and-external-links.md)) and **shell facts** exchanged as Wails
custom events ([ADR 0024](adr/0024-reminders-and-notifications.md)), both amending ADR 0001. The
shell facts are a task ID and day to reveal after a notification click (`reveal`, held by the
shell until the UI emits `shell:ready`), the notification permission (`notifications:check` →
`notifications:status`), opening System Settings (`notifications:settings`), the theme's
window appearance (`theme:set`) and the macOS appearance (`theme:system`, pushed on `shell:ready`
and on every system change, [ADR 0027](adr/0027-theme-choice.md)); they never carry planner data, as tasks and reminders go through the API. Runtime values are imported only by
`App.svelte`, which hands them to the lib seams (`windowfit.ts`, `openurl.ts`, `shell.ts`); the
seams import runtime types only.

`App.svelte` owns the view-wide state and mounts one view, list or grid, over it
([ADR 0020](adr/0020-calendar-views.md)): the `ViewState`, the `/` text `Filter`, the
completion `Grace`, and the priority and status filters' `TaskFilters` (multi-select, with its own
filter `Grace`, [ADR 0047](adr/0047-unified-task-filters.md)). So the filters survive day steps and
view switches, and every view applies them in the same order: show completed and grace (or a
selected Done), then `/`, then the filter strip's counts (`filterCounts`), then the priority and
status filters (`filter-rules.ts`). Each view diffs the matching ids in `$effect.pre`
(`TaskFilters.track`), so a row that stops matching by any route keeps its node for the filter
grace.

The Android app's Today view model holds the same filters in memory (`today/Filters.kt`) and
applies them to the views it reads, as presentation ([ADR 0047](adr/0047-unified-task-filters.md),
refining 0039); both rule copies read `test/fixtures/filters.json`.

## Seams

Each seam has one implementation today; the interface exists because a second is plausible.

| Seam | Interface | Today | Later |
|---|---|---|---|
| Consumers → app | `dayplan.v1.PlannerService` | Connect handler inside the Wails asset server | the same handler on a real HTTP server (phone/web UI, CLI, REST via Vanguard) |
| Adapter → core | `core.Planner` | `core.Service` | — |
| Sync client → replica | `syncclient.Replica`; `syncclient.Store`/`Pairings` ([ADR 0035](adr/0035-sync-client.md), amending 0003) | `core.Service`; `sqlite.Store`, wired by `main` and the Android bridge | — |
| Sync client → worker | `dayplan.sync.v1.SyncService` | HTTPS pinned to the worker's fingerprint: another worker, or the Mac's own hub on loopback ([ADR 0036](adr/0036-hub-mode-and-sync-control.md)) | the Android client |
| UI → sync control | `dayplan.v1.SyncControlService` | Connect handler beside the planner's in the asset server, and on the Android bridge's mux in process ([ADR 0038](adr/0038-android-composition-and-build.md)); never on the network | — |
| Sync control → storage, hub, network | `syncctl.Settings`, `Client`, `Hub`, `Browser`, `Network` | `sqlite.Store`; `syncclient`; `synchub`; `mdns` adapted by `main` | fakes in tests |
| Sync client → local network | `syncclient.Discoverer` | `mdns.Responder` (`dns_sd`) | Android's `NsdManager` |
| Hub → local network | `synchub.Advertiser` | `mdns.Responder`, adapted by `main` | — |
| Core → persistence | `core.Store` (incl. the sync outbox and `Merge`) | SQLite, sync-capable (ADR 0032, 0033) | remote store |
| Core → consumers (push) | `Planner.Subscribe` → `ChangeEvent` | streamed by `WatchChanges` | same |
| Core → consumers (derived value) | `Planner.WatchPendingCount` → latest pending count | streamed by `WatchPendingCount`; read by `dockbadge` | same |
| Core → consumers (screen view) | `Planner.WatchDay` → the view of a day, today by default ([ADR 0039](adr/0039-android-day-views-and-zone.md), [0043](adr/0043-android-gestures-drops-and-day-views.md)) | streamed by `WatchDay`; read by the Android Today screen | same |
| Core → consumers (period views) | `Planner.WatchDays` → the views of up to 7 consecutive days in one value, with the period's counts; `Planner.WatchDayCounts` → the counts of up to 42 days ([ADR 0044](adr/0044-android-calendar-period-views.md)); built in one pass, on the same latest-value watcher as `WatchDay` (`internal/core/watch.go`) | streamed by `WatchDays` / `WatchDayCounts`; read by the Android week agenda and month grid | same |
| Core → consumers (search) | `Planner.SearchTasks` → one page of the tasks whose title or notes contain a text, open by distance to today then done by completion, with the total and a notes excerpt ([ADR 0046](adr/0046-task-search.md)) | the unary `SearchTasks` RPC; read by the Android search overlay | — |
| Core → consumers (entity view) | `Planner.WatchTask` → the view of one task: its notes, subtasks, the other end of each link and their series; a missing or deleted task is in-band (`deleted`) from the first message ([ADR 0045](adr/0045-android-task-detail.md)); on the same latest-value watcher | streamed by `WatchTask`; read by the Android task detail | same |
| Core → consumers (due reminders) | `Planner.WatchReminders` → `DueReminder` | streamed by `WatchReminders`; read by `notify` | same |
| Core → consumers (derived value) | `Planner.WatchNextReminder` → the earliest active reminder | streamed by `WatchNextReminder` | Android's one wake-up ([ADR 0042](adr/0042-android-reminder-delivery.md)) |
| Core → sync client (late-reminder hold) | `core.Syncer` (`Paired`, `Attempt`), bound with `Service.UseSyncer` | `syncclient.Client` ([ADR 0037](adr/0037-late-reminder-hold.md)) | fakes in tests |
| App → OS icon badge | `dockbadge.Badge` | Wails' dock service, in `main.go` | a Linux implementation, fakes in tests |
| App → OS notifications | `notify.Notifier` | Wails' notifications service, in `main.go` (degrades to off without a bundle ID) | a Linux implementation, fakes in tests |
| UI ↔ shell | `ShellBridge` in `shell.ts` | Wails custom events, set up by `App.svelte` | `fakeShell()` in tests and the browser |
| Time | `core.Clock` | `core.SystemClock` | fakes in tests |
| UI → transport | Connect `Transport` in `client.ts` | same-origin fetch to the asset server | HTTP to a remote server |
| UI → OS URL handler | `UrlOpener` in `openurl.ts` | the Wails runtime's `Browser.OpenURL`, set by `App.svelte` | e.g. `window.open` in a web shell |

## Data flow

- **Startup.** The core loads every live task into memory, and the ID and creation time of every
  deleted one, so a generated occurrence can come back under its derived ID (ADR 0009, 0029).
  The UI calls `WatchChanges`, waits for its baseline message (the subscription is live), then
  calls `GetSnapshot` for today ±6 weeks and applies only events newer than the snapshot's
  revision. The window starts hidden and is shown at the UI's first paint, already in the saved
  theme.
- **Commands.** Each command validates, persists through `Store.Apply` in one transaction, then
  updates the in-memory graph and publishes a `ChangeEvent`. A store failure leaves state
  unchanged. Commands carry a `ClientID`: undo history is per client, and clients recognise
  their own changes when they echo back.
- **Undo** (ADR 0005, 0013, 0018, 0022): every command records one undo step, the before and
  after state of each task, each link pair and each series it touched. Each client has its own undo and redo
  stacks in the core (100 steps, 64 clients, in memory). Undo applies the "before" states and redo the "after" states through
  the same path as any command. Deletes are soft (`deleted_at`), so undoing one is an upsert.
  Consecutive steps of one kind on one task coalesce (an edit session, a run of priority changes)
  until another step, an undo or a redo ends the run. Reminder steps record the reminder of each
  task they touched (ADR 0024); only `SetReminder` and `ClearReminder` make them. Each step also records
  the revision it was committed at, so `UndoAt` (`UndoRequest.step_revision`) reverts only a named
  step and fails with FAILED_PRECONDITION otherwise: the phone's delete snackbar undoes exactly
  that delete (ADR 0041).
- **Reminders** (ADR 0024). While something watches `WatchReminders` (the `notify` adapter,
  started with the app), the core sleeps until the next active reminder, capped at 30 s and woken
  by any change, then consumes every due one in a single unrecorded `apply` and streams it, marked
  late when it is a minute or more overdue. Reminders due while the app was quit are consumed on
  the first watch, once. Consuming is a synced write (ADR 0031): another device that learns it in
  time never shows the reminder. On a paired device a late reminder is held until a sync attempt
  that started after it finishes, at most 10 s, then delivered, or dropped if the sync shows it
  was consumed, cleared, finished or moved elsewhere ([ADR 0037](adr/0037-late-reminder-hold.md)). The shell sends one notification per due reminder and withdraws it when
  the task is completed or deleted; a click shows the window and reveals the task; Snooze sets
  the reminder again. On Android ([ADR 0042](adr/0042-android-reminder-delivery.md)) no process
  watches between reminders: one OS wake-up at `WatchNextReminder`'s instant runs a short receiver
  that watches `WatchReminders` until nothing due remains, starts sync passes to release a hold,
  posts the notifications, pushes the consumption and re-arms; snoozes go through the bridge's
  `SnoozeAt` and `SetReminder`.
- **Series beside tasks** (ADR 0022). A task carries only its `series_id`; the API sends each
  active series once as `series[]` beside the tasks of every snapshot page, response, undo/redo
  and change event, and a stop as `removed_series_ids[]`. A task repeats while its series is
  listed. Link relations (`Relations`) stay derived link state on each task.
- **Reads** never touch disk. Views in the UI are projections of one store.

## Domain model

`tasks`: `id`, `parent_id` (subtasks), `day` (subtasks carry their parent's), `rank`, `title`,
`notes`, `priority`, `phase`, `status_note`, `reopen_phase` (the phase to restore while done),
`completed_at`, `postpone_count`, `series_id`, timestamps, `deleted_at`. `reminders`: `task_id`, `remind_at` (Unix ms); at most one per task, kept when the
task is deleted (ADR 0024). `task_links`: `from_id` (the prerequisite), `to_id` (the dependent), `kind`
(`blocks` hard, `depends_on` soft); at most one link per unordered pair of tasks (ADR 0018).
`series`: `id`, the rule (`cadence`, `weekdays`, `n`, `day_of_month`), `anchor_day` and `open_id`
(the open occurrence); a stop leaves a tombstone and its tasks keep `series_id` (ADR 0022).

**Sync records** (ADR 0029, 0032). `task_links`, `reminders` and `series` carry `present`: unlinking,
consuming or clearing a reminder and stopping a series set it to 0 instead of deleting the row,
and loads skip those tombstones. `sync_replica` holds this install's random replica ID and its
hybrid logical clock; `sync_stamps` the stamp of every field group's last write; `sync_outbox` the
newest pending write per group (entity, ID, group, JSON value, schema version, stamp) until sync
acknowledges it. `Store.Apply` records them in the mutation's transaction: it reads every entity
it touches before and after writing, and stamps only the groups whose value changed. Group
values are encoded by the frozen, versioned `domain.…GroupsV1` functions. A migration may run a
Go seed step in its transaction (0007 creates the replica and queues every existing group); a
shipped seed is frozen like its SQL. A local write is stamped above its group's stored stamp
(`HLC.TickAbove`), and `Apply` returns the stamps it recorded.

**Sync client** (ADR 0035). `sync_pairing` (migration 0009) holds at most one row: the worker
pairing (device ID, token, pinned fingerprint, URLs) and the client's progress (the cursor, the
last success and error, skipped records, unauthorized). `dayplan sync pair` stores it and
re-enqueues every register into the outbox, so the next sync pushes the whole replica; `status`
reads it; `unpair` deletes it and keeps the data. While the app runs, the client follows the row
(polled every 2 s), pushes shortly after local changes, keeps `Watch` open, pulls after its
cursor and applies valid records with `ApplyRemote`, skipping invalid ones one by one.

**Remote merge and effective state** (ADR 0033). Other replicas' group writes enter through
`Service.ApplyRemote`: it validates the whole batch (`checkWrite`, the strict `domain` V1
decoders, `domain.CheckTask`), then `Store.Merge` keeps per register the write with the higher
stamp, writes it onto the row and never onto the outbox. What can't go on a row waits in
`sync_held`: groups of an entity that isn't complete yet (a task needs `alive`, `position` and
`title`), unknown entities or groups, and newer schema versions. Received stamps are stored as
received; the clock moves past them but at most to the wall clock + 24 h. Migration 0008 dropped
the foreign keys of `tasks`, `task_links` and `reminders`, since merged rows may point at tasks
this replica doesn't have yet. The core's graph holds the **effective state**: stored parents and
Blocks links that would break a tree or cycle invariant are overridden, taken oldest stamp first
(`domain.IgnoredParents`, `domain.AbsentLinks`), and `core/effective.go` keeps the overridden
stored values and the stamps. Checks never fail a command for a violation a merge left; a
structural command whose own write an override would out-rank writes the overrides out (store
only, never undo history). `updated_at` and `deleted_at` are replica-local, not synced.

Rules (in `domain` and `core`, unit-tested):
- **Carry-over.** Unfinished tasks from past days show on today until done (`domain.Task.InRange`).
- **Complete / reopen.** Completing sets `phase = done` and `completed_at`; it never changes `day`
  or `created_at` (ADR 0015). A range includes the tasks completed within it, whatever their day,
  so views place done tasks by completion date where needed. Completed tasks hide unless
  "show completed" is on. There is one completion path, `Service.complete`, shared by
  `CompleteTask` and `SetPhase` to Done. Completing an open task records its phase in
  `reopen_phase`, and reopening (`UncompleteTask`, and every subtask cascade) restores it, To do
  when none was recorded (ADR 0025).
- **Status and note** (ADR 0025). A task is in one phase: To do, In progress, a waiting status
  (feedback, review, follow-up), Blocked, or Done. Any phase can carry one status note (one line,
  at most 200 code points, trimmed; empty is none). An explicit status (`SetPhase`, `StartTask`,
  `StopTask`) clears the note, in the same step as the status; completing and reopening keep it.
  `SetPhase` can set the status and its note together, and `SetStatusNote` changes only the note.
- **Schedule / postpone / drag to a day** set `day`; postpone also bumps `postpone_count`.
- **Reminders.** A reminder is an instant on top of the task's day, kept to the minute and set
  only in the future, on an unfinished task. It is active while its task is live and unfinished:
  completing or deleting the task hides it with no write, and undoing that brings it back (due at
  once, late, if its time has passed). Moving the task keeps it. A delivered reminder is consumed,
  on every device (a synced write).
  **Snooze** means setting a delivered reminder again (10 minutes, 1 hour, tomorrow 09:00); the
  old day-level snooze is gone, and the API's `snoozed_until` is removed with its number and name
  reserved (ADR 0022).
- **Recurrence** (ADR 0022). A series has one open occurrence. Completing it (`CompleteTask`, or
  `SetPhase` to Done; the waiting statuses and Blocked are open and never generate) or deleting it generates
  the next one in the same intent and undo step, on the first cadence day after both
  today and its day, copying its title, notes, priority, subtasks (reopened) and outgoing links;
  undo and redo replay, never generate. The next occurrence and its subtask copies get IDs derived
  from the series and the occurrence (ADR 0029), so replicas that generate it offline create the
  same tasks. Unfinished occurrences carry over like any task. No task of an active series can be
  a subtask.
- **Blocked** is derived: a task is blocked while any `blocks` predecessor is unfinished or its
  own status is Blocked (ADR 0025); the Blocked status never blocks its dependents. Cycles
  are rejected. `depends_on` is informational. A link is live while both its tasks are live, so
  a deleted task's links are hidden and come back when the delete is undone (ADR 0018).
- **Order** within `(day, parent)` uses fractional ranks: a move rewrites only the moved task, and
  a move to another day also rewrites its descendants' day, keeping their ranks (ADR 0020).

## Performance

Benchmarks (`make bench`) guard the budgets in tenet 9. On an M-series Mac with 10k tasks:
a ±6-week snapshot through the full Connect path takes ~3.7 ms, a command ~0.25 ms.

## Testing

| Kind | Location | What it covers |
|---|---|---|
| Unit | next to the code: `*_test.go`, `ui/src/**/*.test.ts` | one package or component, table-driven, fakes for `Store` and `Clock` |
| Acceptance | `test/acceptance` | the real stack (SQLite, core, Connect handler) through the generated API client only; one test per acceptance criterion |
| End-to-end | `test/e2e` | the real UI against the real core: in-place editing, keyboard, drag and drop, performance budgets |
| Benchmarks | next to the code (`Benchmark*`) | the budgets in tenet 9 |

`make test` runs unit and acceptance tests, `make test-e2e` the end-to-end suite. See
[adr/0010](adr/0010-test-layout.md).

## Generated code

`make gen` runs buf from `api/` and writes Go into `api/gen/dayplan/v1`, OpenAPI into `api/gen/openapi`,
and TypeScript into `ui/src/gen`. Generated code is committed; CI fails if it is stale
(`make gen-check`) or if a PR breaks the API (`make breaking`).
