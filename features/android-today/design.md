# Design: Android Today view (read-only)
Spec: ./spec.md · Exemplar: `WatchPendingCount` end to end (core `internal/core/pending.go` → `connectapi` → Kotlin `shell/ShellViewModel.kt`), android-skeleton (#74) for the Android structure
Visual: **option A, Desk list** (prototype `design-options.html`, https://claude.ai/artifact/3VQB3tnhZvHCSuSDbFASSW), chosen by the user from 3 options.
Critique: architecture r1 (ARCH-1…8) and API r1 (API-1…8) applied; see "Critique log".

## Overview
The Today screen is fed by one new **core read model**, `WatchDay`, a latest-value server stream
(the ADR 0016 shape of `WatchPendingCount`). Each message is the whole local day, ready to render:
top-level tasks in core order, each with **all** its subtasks, whether it is carried over, whether a
prerequisite is unfinished, the live series beside the tasks, the header counts, and the revision.
Kotlin only renders it. It filters completed tasks (a display preference), applies a pending
collapse, formats labels and draws the rows. Kotlin has no rule for range, order, carry-over,
blocking or counting (ADR 0028). The request has no fields today: the view is for the local today. A
later navigation feature adds an optional `day` (unset = today), so the names are day-neutral.

Two core facts force this over a Kotlin port of the desktop store:
1. A one-day `GetSnapshot` misses the done subtasks of a carried parent. Subtasks share the parent's
   day, and done ones completed earlier aren't in range, so progress would undercount. The desktop
   hides this by loading ±42 days plus the carried days. A core view reads every subtask directly.
2. The desktop store mirrors `InRange`, `compareTasks`, `isBlocked` and `statusCounts` in TS. Porting
   them again to Kotlin is the second rule copy that ADR 0028 forbids.

A second, independent fix: **Go's local time zone is UTC on Android**. In `time/zoneinfo_android.go`,
`initLocal` sets `UTC`, with a TODO to read `persist.sys.timezone`, and it ignores `TZ`. So every
core "today" on the phone is the UTC day: the pending count, `InRange`'s completed-today, the
`AddTask` default day, series generation, and midnight. The bridge now takes the device's IANA zone
in `Open` and sets `time.Local` once per process, before the store loads its times. It embeds
`time/tzdata`, because Go searches only `/system/usr/share/zoneinfo/tzdata` and
`/data/misc/zoneinfo/current/tzdata`, and current Android ships tzdata in an APEX.

Day change is the core's job: the day watcher re-checks at local midnight and notifies the day-view
watchers. A resubscribe on return to the foreground reads the current day.

## Diagrams

Placement. Legend: green = new, dashed amber = changed, grey = existing.
```mermaid
flowchart LR
  subgraph Android["android/app (Kotlin, platform only)"]
    TS["today/TodayScreen"]:::new
    VM["today/TodayViewModel"]:::new
    TR["today/TodayRows + Labels"]:::new
    PR["prefs/LocalPrefs"]:::new
    SEED["debug: SeedReceiver"]:::new
    CH["core/CoreHolder + openGo"]:::changed
    BH["core/BridgeHttpClient + GoTransport"]:::existing
  end
  subgraph Bridge["mobile/bridge (Go, composition)"]
    OPEN["Open(dbPath, device, zone, log) + time/tzdata"]:::changed
    CALL["Core.Call / StartStream"]:::existing
  end
  subgraph Adapter["internal/adapter/connectapi"]
    H["WatchDay handler + dayViewToProto"]:::new
  end
  subgraph Core["internal/core"]
    TV["dayview.go: WatchDay"]:::new
    PD["pending.go: watchDay, watchedDay"]:::changed
    PUB["planner.go: publish"]:::changed
  end
  subgraph Domain["internal/domain"]
    D["Task.InRange, Blocked"]:::existing
  end
  TS --> VM --> TR
  VM --> PR
  VM -->|"WatchDay, SetCollapsed"| BH
  SEED -->|"AddTask, AddSubtask, ..."| BH
  CH --> OPEN
  BH --> CALL --> H --> TV --> D
  PUB -->|"notifyDay"| TV
  PD -->|"midnight"| TV
  classDef new fill:#1f9d55,color:#fff,stroke:#1f9d55
  classDef changed fill:#fff7e6,stroke:#d99a0b,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#333
```

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +WatchDay(ctx) chan DayView
  }
  class Service {
    +WatchDay(ctx) chan DayView
    -dayView(day) DayView
    -notifyDay()
  }
  Service ..|> Planner
  class DayView {
    Day domain.Day
    Revision uint64
    Tasks []DayTask
    Omitted int
    Counts DayCounts
    Series []domain.Series
  }
  class LocalPrefs {
    <<interface>>
    +showCompleted Flow~Boolean~
    +setShowCompleted(Boolean)
  }
  class SharedLocalPrefs
  class FakePrefs
  SharedLocalPrefs ..|> LocalPrefs
  FakePrefs ..|> LocalPrefs
  class TodayViewModel {
    +state StateFlow~TodayUiState~
    +toggleCollapsed(id)
    +toggleShowCompleted()
  }
  class CoreHolder {
    -open(dbPath, name, zone) Opened
    +state StateFlow~CoreState~
  }
  class PlannerServiceClientInterface {
    <<interface>>
    +watchDay() ServerOnlyStreamInterface
    +setCollapsed(req) ResponseMessage
  }
  TodayViewModel --> LocalPrefs
  TodayViewModel --> CoreHolder
  TodayViewModel --> PlannerServiceClientInterface
```

Main flow: open, render, a remote change, a collapse (AC-1, AC-7, AC-15).
```mermaid
sequenceDiagram
  participant UI as TodayScreen
  participant VM as TodayViewModel
  participant K as PlannerServiceClient (connect-kotlin)
  participant B as bridge / connectapi
  participant C as core.Service
  UI->>VM: collect state (WhileSubscribed)
  VM->>K: watchDay() on Dispatchers.Default
  K->>B: StartStream WatchDay
  B->>C: WatchDay(ctx)
  C-->>B: DayView (primed, current day)
  B-->>K: WatchDayResponse
  K-->>VM: message, then rows(view, showCompleted, overrides, now)
  VM-->>UI: TodayUiState.Ready
  Note over C: another client commits (publish)
  C->>C: notifyDay marks watchers dirty
  C-->>B: latest DayView, only if it changed (coalesced)
  B-->>VM: WatchDayResponse, re-render
  UI->>VM: tap chevron (parent P)
  VM-->>UI: override P collapsed (immediate)
  VM->>K: setCollapsed(P, true)
  alt OK
    K-->>VM: SetCollapsedResponse (revision R)
    Note over VM: keep override until a view with revision >= R
  else NOT_FOUND or other error
    K-->>VM: ConnectException
    VM->>VM: drop override, Log.w collapse failed
  end
```

Failure path: the stream ends or errors (AC-16).
```mermaid
sequenceDiagram
  participant VM as TodayViewModel
  participant K as PlannerServiceClient
  participant L as Logcat
  loop until cancelled
    VM->>K: watchDay()
    alt messages arrive
      K-->>VM: view, backoff.reset
      VM->>L: today stream recovered (only after a drop)
    else stream ends or ConnectException
      VM->>L: today stream dropped, with reason (first drop of a run)
      VM->>VM: delay backoff.next, 500 ms doubling to 30 s, keep last rows
    end
  end
```

Core watcher lifecycle (per subscriber).
```mermaid
stateDiagram-v2
  [*] --> Primed: WatchDay registers, sends current view
  Primed --> Idle
  Idle --> Building: dirty (publish, ApplyRemote, midnight)
  Building --> Idle: unchanged apart from revision, nothing sent
  Building --> Idle: changed, latest view replaces any unread one
  Idle --> [*]: ctx done (channel closed, day watcher stopped if no watcher of either kind is left)
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `WatchDay` RPC + messages | `api/dayplan/v1/planner.proto` | new | the read model's contract (below); `Task.series_id` doc lists WatchDayResponse among the carriers |
| `dayview.go` (`DayView`, `DayTask`, `DayCounts`, `MaxDayViewTasks`, `(*Service).dayView`, `WatchDay`, `notifyDay`) | `internal/core` | new | builds the day: `InRange(day, day)` top-level tasks, `sortTasks`, every live subtask by (rank, id), `CarriedOver`, `BlockedByPrerequisite` (= `domain.Blocked` on live links), `HasNotes`, live series of the top-level tasks (`s.seriesOf`), counts, the cap; latest-value watchers that send only on change |
| `Planner.WatchDay` | `internal/core/core.go` | changed | new port method |
| `publish` | `internal/core/planner.go:1149` | changed | also calls `notifyDay()` (covers local commands and `ApplyRemote`, `remote.go:142`) |
| `watchDay`, `watchedDay` | `internal/core/pending.go` | changed | one day watcher for both streams. `watchedDay` (new field, replacing the day check on `pendingDay`) is updated on every rollover notify. It starts when the first pending **or** day-view watcher registers and stops when both sets are empty |
| `WatchDay` handler, `dayViewToProto` | `internal/adapter/connectapi` | new | stream handler copying `WatchPendingCount`'s; reuses `taskToProto` (then clears `notes`), `seriesToProto`, `dayToProto` |
| `Open(dbPath, deviceName, zone, log)`, `setZone` | `mobile/bridge/bridge.go` | changed | `setZone(zone)` once per process (`sync.Once`) before `sqlite.Open`; `import _ "time/tzdata"`; unknown/empty zone → keep UTC, log Warn |
| `CoreHolder` open seam, `GoCore.openGo` | `android/.../core` | changed | pass `ZoneId.systemDefault().id` |
| `today/TodayViewModel` | `android/.../today` | new (replaces `shell/ShellViewModel`) | the stream loop with backoff, overrides keyed by revision, pref, minute ticker → `TodayUiState` |
| `today/TodayRows.kt` | `android/.../today` | new | pure `rows(...)`: flatten the view into `RowUi`s (show-completed, collapse incl. overrides), presentation only |
| `today/Labels.kt` | `android/.../today` | new | `cadenceText(Recurrence)` (port of `recurrence.ts` `cadenceText`), `reminderLabel(at, today, zone)`, `isSoon(at, now)` (port of `time.ts`), status names/tags (port of `status.ts`). These are formatting, not product rules |
| `today/TodayScreen.kt`, `today/Glyphs.kt` | `android/.../today` | new (replaces `shell/ShellScreen`) | option A layout; glyphs as `ImageVector`s from the desktop 14×14 paths; core-failed state moved here unchanged; "N more tasks not shown" end line when `omitted > 0` |
| `prefs/LocalPrefs` + `SharedLocalPrefs` | `android/.../prefs` | new | show-completed in SharedPreferences, read and written on `Dispatchers.IO` (StrictMode); key `showCompleted`, default false |
| `ui/theme/Color.kt` | `android/.../ui/theme` | changed | adds `DayplanColors` (CompositionLocal): done-check, priority low/med/high, link-blocked, link-linked, chip, faint, from `tokens.css` light and dark |
| `res/values/strings.xml`, `plurals` | android res | changed | header, tags, empty text, omitted line, TalkBack phrases |
| `debug/SeedReceiver.kt`, `debug/Seed.kt`, `src/debug/AndroidManifest.xml` | `android/app/src/debug` | new | debug-only seed (AC-21) |
| `android/scripts/check-apk.sh` | android | changed | fail if the release APK contains `SeedReceiver` |
| `MainActivity`, `DayplanApp` | android | changed | wire `TodayViewModel` and `SharedLocalPrefs` |
| ADR 0039 + amendment lines in 0011, 0014, 0028, 0038 | `docs/adr` | new/changed | see Proposed ADRs |
| docs | `docs/architecture.md`, `android/README.md` | changed | read model, zone, seed command |

## Interfaces & contracts

Go (`internal/core`):
```go
// MaxDayViewTasks bounds one day view: top-level tasks and their subtasks together. A view that
// would exceed it keeps whole top-level entries in order and reports the rest in Omitted.
const MaxDayViewTasks = 2000

// DayView is the content of one day's view for Day, as of Revision.
type DayView struct {
	Day      domain.Day
	Revision uint64
	Tasks    []DayTask       // top-level, InRange(Day, Day), in (day, rank, id) order, capped
	Omitted  int             // top-level tasks left out by the cap (0 normally)
	Counts   DayCounts       // over every top-level task of the day (cap aside), completed included
	Series   []domain.Series // live series of the top-level tasks in Tasks, each once
}

// DayTask is one task of the view with what the screen shows about it.
type DayTask struct {
	Task                  domain.Task
	Relations             Relations // as Snapshot: links, blocked (phase or prerequisite)
	CarriedOver           bool      // Task.Day before View.Day (a subtask's equals its parent's)
	BlockedByPrerequisite bool      // a BLOCKED_BY prerequisite is unfinished (domain.Blocked), phase aside
	HasNotes              bool      // Task.Notes != "" (the view's proto omits the notes body)
	Subtasks              []DayTask // every live subtask (done ones included) by (rank, id); empty on subtasks
}

type DayCounts struct{ Open, InProgress, Done int }

// In Planner:
// WatchDay streams the local day's view: the current one first, then the latest whenever a
// commit or the local day rollover changes it (apart from Revision). A slow reader gets the
// latest view, never an error; the channel closes when ctx is done.
WatchDay(ctx context.Context) <-chan DayView
```
`Open` counts the phases To do, Waiting for feedback, Waiting for review, Needs follow-up and
Blocked. `InProgress` counts Doing, and `Done` counts Done. This is the desktop `statusCounts`
partition, now in Go.

Coalescing: each watcher has a `dirty chan struct{}` (cap 1) and its own goroutine. On a signal, the
goroutine takes `mu`, builds `dayView(DayOf(now))` and releases `mu`. It compares the view with the
last one it sent, ignoring `Revision`. If the view changed, it replaces any unread value in its out
channel (cap 1). `notifyDay()` is called with `mu` held from `publish` and from the day watcher. It
only does non-blocking sends on the `dirty` channels, so a write never pays for building views.

Bridge:
```go
// Open opens the core at dbPath. zone is the device's IANA time zone (e.g. "Europe/Madrid"):
// the first Open in the process sets time.Local to it (time/tzdata is embedded); later ones
// ignore it. An empty or unknown zone keeps UTC and logs a warning.
func Open(dbPath, deviceName, zone string, log LogSink) (*Core, error)

// setZone is Open's zone step, unexported so a test can run it in its own process.
func setZone(zone string, log *slog.Logger)
```

Kotlin:
```kotlin
// prefs/LocalPrefs.kt
interface LocalPrefs {
    val showCompleted: Flow<Boolean>          // emits the stored value first (read on IO)
    suspend fun setShowCompleted(value: Boolean)
}

// today/TodayUiState.kt
sealed interface TodayUiState {
    data object Starting : TodayUiState                       // header date only, no list
    data class Ready(
        val day: LocalDate, val counts: Counts, val showCompleted: Boolean,
        val rows: List<RowUi>,                                 // empty → "Nothing planned for today."
        val omitted: Int,                                      // > 0 → "N more tasks not shown"
    ) : TodayUiState
    data class Failed(val reason: String) : TodayUiState
}
data class Counts(val open: Int, val inProgress: Int, val done: Int)
data class RowUi(
    val id: String, val depth: Int, val title: String, val status: Status, val priority: Priority,
    val carriedOver: Boolean, val blockedByPrerequisite: Boolean, val linked: Boolean,
    val hasNotes: Boolean, val statusNote: String?, val cadence: String?, val reminder: ReminderUi?,
    val progress: Progress?,   // done/total + expanded, top-level parents only
)
data class Progress(val done: Int, val total: Int, val expanded: Boolean)
data class ReminderUi(val label: String, val soon: Boolean, val at: Instant)

// today/TodayRows.kt
fun rows(view: WatchDayResponse, showCompleted: Boolean, overrides: Map<String, Boolean>,
         now: Instant, zone: ZoneId): List<RowUi>

// today/TodayViewModel.kt
class TodayViewModel(holder: CoreHolder, prefs: LocalPrefs, clock: Clock = Clock.systemDefaultZone(),
                     calls: CoroutineDispatcher = Dispatchers.Default) : ViewModel() {
    val state: StateFlow<TodayUiState>
    fun toggleCollapsed(id: String)
    fun toggleShowCompleted()
}

// core/CoreHolder.kt seam (changed): open: (dbPath: String, name: String, zone: String) -> Opened
```
Rules for the Kotlin side:
- `linked` means the task has a link and isn't `blockedByPrerequisite`. A task that is
  `blockedByPrerequisite` shows the blocked glyph instead.
- The status check and the Blocked *tag* come from the phase. The blocked *glyph* comes from
  `blockedByPrerequisite`.
- A cadence shows when the task is top-level and its `series_id` is in the view's `series`.

Collapse override: `overrides[id] = (value, answeredRevision?)`. Tapping sets it with no revision.
- On OK, it records `SetCollapsedResponse.revision`. The override clears on the first view whose
  `revision >=` that revision. A no-op answer carries the current revision, so a view at that
  revision or newer clears it.
- On an error, it clears at once and logs the error.
- A stale view that arrives after the answer, with a lower revision, keeps the override.

Backoff (TodayViewModel): 500 ms, doubling to 30 s, reset when a message arrives. These are the
desktop's `RESYNC_MIN_MS`/`RESYNC_MAX_MS`. The minute ticker (for the `soon` accent) emits at each
wall-clock minute boundary while it is collected.

## API design
```proto
  // WatchDay streams the local day's view, the content of the Today screen: the current view
  // first, then the latest whenever any client's change (or a sync merge) or the local day
  // rollover changes it; a change that doesn't alter the view sends nothing. A slow reader gets
  // the latest view: the stream is never aborted for falling behind. "Today" is the local day of
  // the device running the core. It ends when the client cancels or the connection closes; a
  // client that still wants updates resubscribes.
  // Errors: INTERNAL on an unexpected core failure.
  rpc WatchDay(WatchDayRequest) returns (stream WatchDayResponse);

// WatchDayRequest opens a day-view stream. It has no fields: the view is for the local today.
message WatchDayRequest {}

// WatchDayResponse is one day view. Not paged: at most 2000 tasks (top-level and subtasks
// together), with task notes left out; tasks beyond the cap are counted in omitted.
message WatchDayResponse {
  // The local day the view is for.
  google.type.Date day = 1;
  // Revision of the latest change the view includes; compare with a mutation response's
  // revision to know whether the view reflects it.
  uint64 revision = 2;
  // The day's top-level tasks: those planned for day, unfinished ones from earlier days (carried
  // over) and ones completed on day, in (day, rank, id) order. Empty when nothing is planned.
  repeated DayTask tasks = 3;
  // Splits every top-level task of the day by phase (omitted ones included).
  DayCounts counts = 4;
  // Live repeating series of the top-level tasks in tasks, each once.
  repeated Series series = 5;
  // Number of top-level tasks left out of tasks by the size cap (from the end of the order); 0
  // normally, never negative.
  int32 omitted = 6;
}

// DayTask is a task of a day view.
message DayTask {
  // The task, with links, blocked, collapsed, remind_at and status_note. notes is always empty
  // here (see has_notes; GetTask reads it).
  Task task = 1;
  // Planned for a day before the view's day; the same as its parent's on a subtask.
  bool carried_over = 2;
  // A BLOCKED_BY prerequisite is unfinished, whatever the task's own phase.
  bool blocked_by_prerequisite = 3;
  // The task has notes.
  bool has_notes = 4;
  // Every live subtask, completed ones included, by (rank, id); one level deep (empty on
  // subtasks).
  repeated DayTask subtasks = 5;
}

// DayCounts splits a day view's top-level tasks by phase; each is never negative.
message DayCounts {
  // In PHASE_TODO, PHASE_WAITING_FOR_FEEDBACK, PHASE_WAITING_FOR_REVIEW, PHASE_NEEDS_FOLLOW_UP or
  // PHASE_BLOCKED.
  int32 open = 1;
  // In PHASE_DOING.
  int32 in_progress = 2;
  // In PHASE_DONE.
  int32 done = 3;
}
```
| RPC | HTTP | Errors | Auth |
|---|---|---|---|
| `WatchDay` | none (a server stream, like `WatchPendingCount`; no `google.api.http`) | `INTERNAL` | local (bridge / webview mux), like every planner RPC |

Compatibility:
- Only additions. The reviewer ran `buf lint`, `format` and `breaking` against `origin/mobile` on the r0 shape, and all were clean. They are re-run in the contracts slice.
- `Task.series_id`'s doc adds WatchDayResponse to the messages that carry its series.
- TS and Kotlin clients regenerate (`make gen`). The desktop doesn't call `WatchDay`.
- Evolution: navigation adds `optional google.type.Date day = 1` to `WatchDayRequest`, where unset means today.

## Data model & migrations
None. `show completed` is a SharedPreferences boolean. Backup already excludes the `sharedpref`
domain (`check-apk.sh`).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Range / carry-over / order | reuse | `domain.Task.InRange`, `sortTasks` (`planner.go`) | the core's own rule, as in `Snapshot` |
| Prerequisite blocked | reuse | `domain.Blocked` (`link.go:108`), `s.relations` | the same as `Task.blocked` minus the phase |
| Latest-value watcher, day rollover | extend | `WatchPendingCount` pattern; `watchDay`, `untilNextLocalMidnight` (`pending.go`) | one day watcher, with its own `watchedDay`, serves both streams |
| Change notification | extend | `publish` (`planner.go:1149`) | the one fan-out point for local commands and `ApplyRemote` |
| Proto conversion | reuse | `taskToProto`, `seriesToProto`, `dayToProto` (`connectapi/convert.go:135,305`) | |
| Series beside tasks | reuse | `s.seriesOf` (`planner.go:217`) | the API's side-record shape |
| Status counts | new (Go) | `DayCounts` | moved from TS's `statusCounts`. The desktop keeps its own copy, which predicts optimistic writes |
| Kotlin stream loop + backoff | extend | `ShellViewModel.pendingCounts` pattern | adds exponential backoff and logs. `ShellViewModel` is replaced, so there's no second copy |
| JVM test fakes | reuse | `core/Fakes.kt` (`FakeTransport`, `envelope`, `endOfStream`) | |
| Instrumented helpers | extend | `TestSupport.kt` (`add`, `complete`, `everything`, `deleteEverything`), plus new `addSub`, `setPhase`, `link`, `setReminder`, `setRecurrence`, `setCollapsed`, `setNotes`, `setStatusNote` | shared by the Today tests, the seed test and the perf test |
| Go acceptance helpers | extend | `test/acceptance/harness` (`Add`, `AddSub`, `SetPhase`, `Link`, `Complete`, `Watch`, settable clock), plus a new `harness.WatchDay(t, c)` reader | per learnings: no copies in each test folder |
| Labels (cadence, reminder, soon, status names) | new (Kotlin port of TS formatting) | `today/Labels.kt` | presentation. The TS twins are `recurrence.ts`, `time.ts` and `status.ts`; table-tested on the same cases as their vitest files |
| Glyphs | new | `today/Glyphs.kt` (`ImageVector`s from the desktop 14×14 paths) | there are no Android glyph assets yet |
| Seed data | new | `debug/Seed.kt` | no seed exists anywhere; debug only (settled) |

There is no **Extract**: the TS store keeps its rules for optimistic prediction, and Kotlin has no copy of them.

## Architecture compliance
| Rule | How |
|---|---|
| No product rule in Kotlin (ADR 0028) | range, order, carry-over, prerequisite blocking, counts and live series come from `WatchDay`. Kotlin filters by a display preference and formats |
| Paged / bounded reads (ADR 0011, 0014) | a view stream is bounded by shape (no notes body) and by a server cap (`MaxDayViewTasks`, `omitted`). ADR 0039 amends 0011 and 0014 for view streams |
| `core` imports no adapters or api | `dayview.go` uses `domain` only; proto conversion is in `connectapi` |
| Generated clients never on the main thread | the VM's flow is `flowOn(calls)`; `setCollapsed` runs in `viewModelScope.launch(calls)`; prefs run on IO |
| One `CoreHolder` per process; Close gates every entry point | unchanged. `WatchDay` is a normal stream under the bridge's gate and the core ctx |
| Change-stream consumers resubscribe with bounded backoff | the VM loop: 500 ms to 30 s, reset on success |
| Every server stream sends an opening message | `WatchDay` sends the current view first |
| A stream message queued behind a call is stale (learnings) | overrides clear by revision, not by arrival order |
| Colors only from `Color.kt`; no dynamic color | the new tokens go in `Color.kt` |
| Time zone | no cgo. `time.Local` is set once, before the store loads and before any core goroutine starts (`sync.Once`); `time/tzdata` is embedded |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 counts | core `dayView`, `TodayScreen` header | Go acceptance (counts) + instrumented (text) |
| AC-2 contents/order | core `dayView` | Go acceptance (settable clock: done yesterday, completed today) |
| AC-3 hidden + toggle | `rows`, VM, `TodayScreen` | JVM (rows) + instrumented |
| AC-4 persists | `SharedLocalPrefs` | instrumented (second `SharedLocalPrefs` instance / activity recreate) |
| AC-5 subtasks/progress | core `dayView` (all subtasks), `rows` | Go acceptance (done subtask of a carried parent) + instrumented |
| AC-6 stored collapse | `rows` | JVM + instrumented |
| AC-7 collapse writes | VM, `SetCollapsed` | instrumented (GetTask after tap) |
| AC-8 collapse failure | VM overrides | JVM (FakeTransport answers NOT_FOUND; a stale lower-revision view after an OK answer keeps the override) + instrumented (delete, then tap) |
| AC-9 status/tag/note | `Labels`, `TodayScreen` | JVM (table) + instrumented |
| AC-10 priority | `TodayScreen` (semantics) | instrumented |
| AC-11 carried | core `dayView` | Go acceptance + instrumented |
| AC-12 notes/series | core (`has_notes`, series), `Labels.cadenceText` | Go acceptance + JVM + instrumented |
| AC-13 links/blocked live | core (`blocked_by_prerequisite`; dependents re-evaluated on every view build) | Go acceptance + instrumented |
| AC-14 reminder chip | `Labels`, VM minute ticker | JVM (controllable clock) + instrumented (now+30 min / +3 h / tomorrow) |
| AC-15 live changes | core `notifyDay`, VM | Go acceptance (the stream sees each change) + instrumented |
| AC-16 recovery | VM loop, backoff, logs | JVM (stream ends / errors, then a later message) |
| AC-17 empty | `TodayScreen` | instrumented |
| AC-18 never wait | VM, StrictMode | instrumented (the existing ac17 pattern) |
| AC-19 day change | core day watcher → day-view watchers | Go acceptance (settable clock over midnight, with only a day-view watcher: one notify per rollover) + JVM (a new `day` re-renders) |
| AC-20 TalkBack | `TodayScreen` semantics | instrumented (semantics tree) |
| AC-21 seed | `debug/*`, `check-apk.sh` | instrumented on debug (invoke the receiver) + `check-apk.sh` on release |
| AC-22 perf | all | `@Perf` instrumented (`TodayPerfTest`, seed with long notes and links) + Go `BenchmarkDayView` (10k tasks, long notes, links) |
| AC-23 light/dark | `Color.kt` | `ThemeTest` extended (pixel sample of a priority dot and the done check) + human check |
| AC-24 cap (proposed) | core cap, `TodayScreen` end line | Go unit (at the cap: whole entries kept, `omitted`, counts over all) + JVM (end line) |
| zone fix (rollout, no AC) | bridge `setZone`, `time/tzdata` | Go test in `mobile/bridge` in its own test binary (`setZone("Asia/Tokyo")` sets `time.Local`; `LoadLocation` works without device paths) + instrumented: `WatchDay.day` equals Kotlin `LocalDate.now()` |

## Security considerations
- `SeedReceiver` lives only in `src/debug`. It's `exported` but guarded by
  `android:permission="android.permission.DUMP"`, which the adb shell holds and apps don't.
  `check-apk.sh` asserts it is absent from the release APK.
- Logs name task IDs and error codes only, never titles or notes.
- No new network surface: `WatchDay` is served on the same in-process mux.
- The view's size is bounded (notes body omitted, `MaxDayViewTasks`).

## Alternatives considered
### Kotlin port of the desktop store (GetSnapshot + WatchChanges + overlay): rejected
It needs Kotlin copies of `InRange`, `compareTasks`, `isBlocked` and `statusCounts` (ADR 0028),
plus the ±42-day and carried-days loading to get progress right. A read model is less code, and the
rules stay tested in Go.
### WatchChanges as a trigger + re-page `GetSnapshot(today, today)`: rejected
It needs no `InRange` copy, but progress still undercounts, `isBlocked` and the counts are still
copied, and each change costs two round trips.
### Paging the view: rejected
A latest-value view re-sends the whole value. Pages would need a revision handshake across pages,
which is the snapshot protocol again. A shape bound plus a cap keeps one message (ADR 0039).
### A per-task `recurrence` field instead of `series` beside the tasks: rejected (API-1)
It breaks the documented `Task.series_id` side-record contract.
### Setting the zone through `TZ`, or a separate `SetTimeZone` call: rejected
Android's `initLocal` ignores `TZ`. A separate call can race the core's first read and is easy to
forget. A parameter on `Open` makes the zone part of opening.

## Risks & open points
- **Spec amendments to confirm at the gate:**
  - **AC-16:** `WatchDay` is latest-value and never ABORTs. AC-16 becomes "when the Today stream ends or fails", tested by dropping the stream with the fake transport (JVM).
  - **AC-24 (new):** a day over the cap shows its first tasks and a final "N more tasks not shown" line, and the counts still cover every task.
- **Zone change while the app runs:** `time.Local` is set once per process, so a new zone takes effect at the next process start. Not handled here; it goes to the learnings inbox for the android-sync or editing feature.
- **Skeleton tests retire:** `ShellTest` ac15 (live count) and `ShellViewModelTest` are replaced by the Today tests. `WatchPendingCount` stays in the API for the desktop badge.
- **`Task.blocked` vs `blocked_by_prerequisite`:** both are on the wire. Kotlin uses `blocked_by_prerequisite` for the glyph and the phase for the tag.
- **APK size:** `time/tzdata` adds about 450 KB to the AAR.

## Critique log
- ARCH-1 (blocking): fixed with the cap and `omitted`, and ADR 0039 amends 0011/0014.
- ARCH-2: fixed with `has_notes`; the notes body is cleared.
- ARCH-3 / API-4: fixed; overrides clear by revision.
- ARCH-4: fixed; `time/tzdata` is embedded, with tests.
- ARCH-5: fixed with `watchedDay` and a shared watcher lifetime.
- ARCH-6: fixed; `setZone` runs in its own test binary.
- ARCH-7: fixed with a line in ADR 0039.
- ARCH-8: fixed in the diagram and names.
- API-1: fixed; `series` sits beside the tasks.
- API-2: fixed; renamed to `WatchDay`/`DayTask`/`DayCounts`.
- API-3: fixed; the view is sent only on change, its bound is documented, and the benchmark has long notes.
- API-5: fixed; renamed to `blocked_by_prerequisite`.
- API-6: fixed; renamed to `carried_over`, and the docs cover subtasks.
- API-7: fixed; the docs use phase terms.
- API-8: fixed; the range is stated inline and the empty case documented.

## Proposed ADRs
- **0039: Android reads screen views from the core; the bridge sets the process time zone.** The
  highest number on `mobile` and on every local branch and worktree is 0038, and no in-flight design
  claims 0039. Amendment lines go into each of these, in the same change:
  - **0028:** reads come from core view streams like `WatchDay`; the overlay holds only pending writes.
  - **0011 / 0014:** a latest-value view stream is bounded by its shape and a server cap with an `omitted` count, instead of pages.
  - **0038:** `Open` takes the zone and embeds tzdata.
  - **0011's rollback notice:** Android view-preference writes such as collapse revert silently; intent writes (feature 12) keep the inline notice.
