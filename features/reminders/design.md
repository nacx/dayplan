# Design: Task reminders with macOS notifications
Spec: ./spec.md · Settled: ./settled.md · Exemplar features: **dependencies** (a separate entity beside tasks: store port additions, undo maps, derived read model; ADR 0018) and **dock-badge** (a watched core stream that runs background work only while watched, consumed by a shell adapter behind a port; ADR 0016). Visual option: **B v2** (prototype: `design-options.html`, https://claude.ai/artifact/FGS1guNMpfDu4Z9CGPD134).

## Overview
A reminder is a **separate entity keyed by task** (like a link), not a field of `domain.Task`: one
`reminders` row per task holding an instant. It is stored in a new table, loaded into the core's
memory at `New` (including reminders of soft-deleted tasks), written only through `Service.apply`
with its own before/after maps in undo steps. Because it is not part of the task value, task undo
steps (complete, move, edit) never carry or resurrect a reminder, and only reminder intents
(`SetReminder`, `ClearReminder`) are reminder undo steps.

A reminder is **active** while its task is live and unfinished. Completing or deleting a task
cancels it by derivation (inactive, nothing is written) and undoing that restores it, which is AC-8/9
with no extra state. Reads expose only the active reminder, folded into the per-task derived state
(`core.Relations.Reminder`, like `Blocked`), so every read path (results, snapshot, events, undo/redo
answers) carries it.

The core owns the **schedule**: `WatchReminders` is a stream that, while at least one consumer
watches, wakes at the next active reminder (capped like the day watcher, so sleep and clock jumps are
caught), **consumes** every due one in a single unrecorded `apply` (the row is removed, the change is
published, the glyph goes away), and sends a `DueReminder` to every watcher. Reminders due while the
app was quit are consumed on the first iteration after the shell starts watching, marked late.

The **shell** delivers. A new `internal/adapter/notify` (stdlib + `core` + `domain`, behind a narrow interface; its own depguard rule) consumes
`WatchReminders`, sends one macOS notification per due reminder through a `Notifier` port
(implemented in `main.go` with Wails' notifications service), turns Snooze actions into
`SetReminder` calls, withdraws a delivered notification when its task is completed or deleted
(through `Subscribe`), and asks for permission at first use. A notification click shows the window
and sends the UI a `reveal` Wails event; the UI's `ShellBridge` seam turns it into
`ViewState.reveal(id, day)`.

The UI adds the option-B affordances: a right-edge reminder slot on every row (chip with time when
set, a hover-only 14 px bell when not, the same click position), `r`, and a `ReminderPopover` on the
shared `Popover` with four quick-choice chips (`1`–`4`), a `MiniCalendar` built on `monthGrid`, a
time field with ±15 min steppers, Remove, and the "notifications are off" hint.

The never-used day-level snooze (`SnoozedUntil`) is retired: the domain field and the store's use of
the column go, and the proto field is marked deprecated (no breaking change).

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, existing = grey.

```mermaid
flowchart LR
  classDef new fill:#fde3d7,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:5 3,color:#18181b
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#18181b

  subgraph UI["ui/"]
    RP["ReminderPopover + MiniCalendar"]:::new
    TR["TaskRow (reminder slot)"]:::changed
    TS["TaskStore (setReminder/clearReminder)"]:::changed
    SB["ShellBridge (reveal, permission)"]:::new
    VS["ViewState.reveal"]:::changed
  end
  subgraph Contract["api/"]
    PR["planner.proto: SetReminder, ClearReminder, WatchReminders, Task.remind_at"]:::changed
  end
  subgraph Adapters["internal/adapter"]
    CA["connectapi"]:::changed
    NT["notify.Run / Respond"]:::new
  end
  subgraph Core["internal/core"]
    SV["Service: reminders map, apply, scheduler"]:::changed
  end
  subgraph Domain["internal/domain"]
    DR["Reminder, ReminderAt rules, SnoozeAt"]:::new
  end
  subgraph Store["internal/store/sqlite"]
    MG["migration NNNN_reminders + LoadReminders"]:::new
  end
  subgraph Shell["main.go (Wails)"]
    WN["wailsNotifier + response/reveal wiring"]:::new
  end
  OS[("macOS UNUserNotificationCenter")]:::existing

  RP --> TS
  TR --> RP
  TS -->|Connect| CA
  CA --> SV
  SV --> DR
  MG --> SV
  NT -->|WatchReminders, SetReminder, Subscribe| SV
  WN --> NT
  WN --> OS
  WN -->|"Wails event: reveal, notifications:status"| SB
  SB --> VS
```

Interfaces and implementations.

```mermaid
classDiagram
  class Planner {
    <<interface>>
    +SetReminder(ctx, SetReminder) Result
    +ClearReminder(ctx, ClearReminder) Result
    +WatchReminders(ctx) ~-chan DueReminder~
  }
  class Store {
    <<interface>>
    +LoadReminders(ctx) []Reminder
    +Apply(ctx, Mutation) error
  }
  class Clock {
    <<interface>>
    +Now() Time
  }
  class Service
  class SqliteStore
  class memStore
  class Notifier {
    <<interface>>
    +Authorize() (bool, error)
    +Send(Notification) error
    +Withdraw(id string)
  }
  class Reminders {
    <<interface>>
    +WatchReminders(ctx) ~-chan DueReminder~
    +Subscribe(ctx) ~-chan ChangeEvent~
    +SetReminder(ctx, SetReminder) Result
  }
  class wailsNotifier
  class fakeNotifier
  class recordingNotifier
  class Fixed
  class Settable
  Service ..|> Planner
  SqliteStore ..|> Store
  memStore ..|> Store
  Fixed ..|> Clock
  Settable ..|> Clock
  Service --> Store
  Service --> Clock
  Service ..|> Reminders
  wailsNotifier ..|> Notifier
  fakeNotifier ..|> Notifier
  recordingNotifier ..|> Notifier
  NotifyRun --> Reminders
  NotifyRun --> Notifier
  class NotifyRun["notify.Run / notify.Respond"]
```

Main flow: a reminder comes due and is delivered (AC-10, AC-12), then the user clicks it (AC-14).

```mermaid
sequenceDiagram
  participant Sh as main.go (Wails)
  participant N as notify.Run
  participant C as core.Service
  participant St as sqlite.Store
  participant OS as macOS
  participant UI as UI (ShellBridge)
  Sh->>N: ApplicationStarted: go notify.Run(notifyCtx, planner, wailsNotifier, clock, log)
  N->>C: WatchReminders(ctx)
  Note over C: first watcher starts watchReminders
  loop until ctx ends
    C->>C: due := active reminders with At <= Now
    alt some due
      C->>St: Apply(Mutation{ReminderRemove: ids})
      alt store ok
        C->>C: drop from memory, publish ChangeEvent (Origin "dayplan.reminders"), no undo step
        C-->>N: DueReminder{TaskID, Title, Day, At, Late}
        N->>OS: Send(Notification{ID: taskID, Title, Body, Day}) with category reminder added by wailsNotifier
      else store fails
        C->>C: keep reminders, retry on next wake (nothing sent)
      end
    end
    C->>C: wait min(next At - Now, reminderCheck 30s), or a kick from apply
  end
  OS-->>Sh: OnNotificationResponse(DEFAULT_ACTION, ID=taskID, UserInfo{day})
  Sh->>Sh: window.Show() and Focus()
  Sh->>UI: Event "reveal" {id, day} (or kept until the UI emits "shell:ready")
  UI->>UI: ViewState.reveal(id, day): list mode, focus day (today if carried), select + scroll
  alt task gone or done (AC-16)
    UI->>UI: focus today, nothing selected
  end
```

Snooze and the failure path (AC-15, AC-16).

```mermaid
sequenceDiagram
  participant OS as macOS
  participant Sh as main.go
  participant N as notify.Respond
  participant C as core.Service
  OS-->>Sh: response ActionIdentifier "snooze-1h", ID=taskID
  Sh->>N: Respond(ctx, r, clock, Response{TaskID, Snooze: SnoozeOneHour}, log)
  N->>C: SetReminder{Client "dayplan.shell", ID, At: domain.SnoozeAt(now, SnoozeOneHour)}
  alt task live and unfinished
    C-->>N: Result (reminder pending, change published, UI chip shows the new time)
  else task completed (ErrPrecondition) or deleted (ErrNotFound)
    C-->>N: error
    N->>N: log at Debug, set nothing
  end
```

Reminder lifecycle (derived states; only Set/Clear/consume write).

```mermaid
stateDiagram-v2
  [*] --> Pending: SetReminder (future)
  Pending --> Pending: SetReminder (replace)
  Pending --> [*]: ClearReminder
  Pending --> Inactive: task completed / deleted (nothing written)
  Inactive --> Pending: un-complete / undo delete (At in future)
  Inactive --> Due: un-complete / undo delete (At passed)
  Pending --> Due: clock reaches At (while watched)
  Due --> [*]: consumed (row removed, DueReminder sent once)
```

Data model.

```mermaid
erDiagram
  tasks ||--o| reminders : "has at most one"
  reminders {
    TEXT task_id PK "FK tasks(id)"
    INTEGER remind_at "Unix ms UTC"
  } 
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `domain.Reminder`, `ReminderAt`, `Snooze`/`SnoozeAt` | `internal/domain/reminder.go` | new | Value type; pure rules: an instant is truncated to the minute and valid only after the current minute; snooze choices → instant (10 min, 1 h, tomorrow 09:00 in `now`'s location) |
| `domain.Task.SnoozedUntil` | `internal/domain/task.go` | changed (removed) | Retired field |
| `Store.LoadReminders`, `Mutation.ReminderUpsert/ReminderRemove` | `internal/core/core.go` | changed | Persistence port additions (like links) |
| `Service.reminders`, `SetReminder`, `ClearReminder`, `reminderOf`, `apply` lines | `internal/core/reminders.go`, `planner.go`, `undo.go` | new/changed | Commands, the map, undo maps (`remindersBefore/After`), `touched()`, a `kick` to the scheduler |
| `Service.WatchReminders`, `watchReminders`, `fireDue` | `internal/core/reminders.go` | new | The scheduler, running only while watched (ADR 0016 pattern) |
| `waitFor` | `internal/core/wait.go` | new (extracted) | "Sleep until d, capped, or until ctx/kick": shared by `watchDay` and `watchReminders` |
| `core.Relations.Reminder` | `internal/core/core.go`, `links.go` (`relations`, `equalRelations`) | changed | Active reminder in every read model. `relations()` sets `Reminder` before its no-links early return; `equalRelations` compares it (so event widening sees reminder changes); the docs of `Relations`, `Snapshot.Relations`, `Result.Relations` and `ChangeEvent.Relations` say "derived per-task state (links, blocked, active reminder)" |
| `core.WithReminderCheck` | `core.go` | new | Option for the scheduler's cap (default 30 s), like `WithDayCheck` |
| sqlite reminders | `internal/store/sqlite/store.go`, `migrations/NNNN_reminders.sql` | new/changed | STRICT table, load, apply in the same transaction; stop reading/writing `snoozed_until_day` |
| connectapi | `server.go`, `convert.go` | changed | Three handlers, `taskToProto` folds `reminder`, `dueToProto`, deprecated field left unset |
| `notify` adapter | `internal/adapter/notify/notify.go` | new | `Run` (watch → Send; Subscribe → Withdraw; first pending reminder → Authorize), `Respond` (snooze → SetReminder), `Body` text |
| Shell wiring | `main.go` | changed | A shell-owned `optionalNotifications` service wrapping Wails' notifications service: its `ServiceStartup` logs a failure at Warn and returns nil, so the app always launches (then `wailsNotifier.Authorize` answers false, `Send`/`Withdraw` do nothing). `wailsNotifier` registers the `reminder` category + actions; `OnNotificationResponse` set before `app.Run()` regardless of startup; reveal and permission events; `/usr/bin/open` for the System Settings URL; `notify.Run` on a ctx cancelled in `OnShutdown` next to `stopBadge()` |
| Info.plist / Info.dev.plist | `build/darwin/` | changed | `NSUserNotificationAlertStyle = alert` |
| `testutil.Fixed`/`Settable` | `internal/testutil/clock.go` | new (extracted) | The pending clock extraction duty; every copy migrates |
| e2e server | `test/e2e/server` | changed | Runs `notify.Run` with a recording notifier per reset; `GET /__e2e/notifications`, `POST /__e2e/respond`; `WithReminderCheck(50ms)` |
| `TaskStore.setReminder/clearReminder` | `ui/src/lib/stores/tasks.svelte.ts` | changed | Optimistic ops, predict, call |
| `ReminderPopover`, `MiniCalendar` | `ui/src/lib/components/` | new | The picker (option B v2) |
| `TaskRow` reminder slot | `ui/src/lib/components/TaskRow.svelte` | changed | Chip / hover bell at the right edge; expanded-row line |
| `time.ts` | `ui/src/lib/time.ts` | new | `shortTime`, `reminderLabel`, `quickChoices(now)`, `isSoon`, `combine(day, "HH:MM")` |
| `Minute` | `ui/src/lib/minute.svelte.ts` | new | Reactive now, ticking on the minute (+30 s check), for chip accent and quick-choice times |
| `ShellBridge` | `ui/src/lib/shell.ts` | new | Seam over `@wailsio/runtime` **Events only** (the UI never calls the notifications binding); Wails impl + test fake |
| `ViewState.reveal` | `ui/src/lib/view.svelte.ts` (+ TaskList honouring `pendingReveal`) | changed | Reveal a task by id and day |
| TaskList / CalendarGrid keys and hints | components | changed | `r` |
| Docs | `docs/architecture.md`, `docs/design.md`, `docs/adr/NNNN-reminders.md` | changed/new | Rules, keys, ADR |

## Interfaces & contracts

Go, domain (`internal/domain/reminder.go`):
```go
// Reminder is a task's one reminder: an instant, kept to the minute.
type Reminder struct {
	Task ID
	At   time.Time
}

// ReminderAt truncates at to the minute and reports whether it is later than now's minute.
func ReminderAt(at, now time.Time) (time.Time, bool)

// Snooze is a re-notify choice offered on a delivered reminder.
type Snooze int

const (
	SnoozeTenMinutes Snooze = iota + 1
	SnoozeOneHour
	SnoozeTomorrow // tomorrow 09:00 in now's location
)

// SnoozeAt returns the instant a snooze choice sets, from now, truncated to the minute.
func SnoozeAt(now time.Time, s Snooze) time.Time

// TomorrowMorning is the hour used by "tomorrow" choices (shared with the UI's quick choices).
const TomorrowMorning = 9
```

Go, core (`internal/core/core.go` additions):
```go
type Planner interface {
	// ... existing methods ...
	SetReminder(ctx context.Context, cmd SetReminder) (Result, error)
	ClearReminder(ctx context.Context, cmd ClearReminder) (Result, error)
	// WatchReminders streams due reminders. While at least one watcher exists the core
	// consumes every active reminder whose time has come (at most once) and sends it to every
	// watcher. The channel closes when ctx ends.
	WatchReminders(ctx context.Context) <-chan DueReminder
}

// SetReminder sets (or replaces) the reminder of an unfinished task.
type SetReminder struct {
	Client ClientID
	ID     domain.ID
	At     time.Time
}

// ClearReminder removes a task's reminder; no-op if it has none.
type ClearReminder struct {
	Client ClientID
	ID     domain.ID
}

// DueReminder is a reminder the core consumed because its time came.
type DueReminder struct {
	TaskID domain.ID
	Title  string
	Day    domain.Day // the task's own day (the UI applies carry-over)
	At     time.Time
	Late   bool // delivered LateAfter or more after At (missed while quit, asleep, or restored)
}

// LateAfter is how far past its time a reminder counts as late.
const LateAfter = time.Minute

// ReminderClient is the origin of the changes the scheduler makes when it consumes reminders.
const ReminderClient ClientID = "dayplan.reminders"

// DefaultReminderCheck caps the scheduler's sleep, so sleep/wake and clock changes are noticed.
const DefaultReminderCheck = 30 * time.Second

// WithReminderCheck sets the scheduler's cap; non-positive values are ignored.
func WithReminderCheck(d time.Duration) Option

type Relations struct {
	Links   []LinkRef
	Blocked bool
	// Reminder is the task's active reminder: zero when it has none or the task is done.
	Reminder time.Time
}

type Store interface {
	// ... Load, LoadLinks, Apply ...
	// LoadReminders returns every stored reminder, including those of deleted tasks.
	LoadReminders(ctx context.Context) ([]domain.Reminder, error)
}

type Mutation struct {
	// ... existing ...
	// ReminderUpsert stores reminders, each replacing the task's reminder.
	ReminderUpsert []domain.Reminder
	// ReminderRemove deletes the reminder of each task; absent is not an error. Applied first.
	ReminderRemove []domain.ID
}
```
Command rules (in `reminders.go`): `validClient`; canonical UUID; `get` → `ErrNotFound` (unknown or
deleted); task done → `ErrPrecondition`; `domain.ReminderAt(at, clock.Now())` false → `ErrInvalid`;
the same instant → no-op (current revision, no step). `ClearReminder` deletes the stored reminder
whatever the task's phase (on a completed task it drops the inactive one, as an undo step with a new
revision and the visible task unchanged); with no stored reminder at all → no-op. A step is `reminderChange(id, before, after *domain.Reminder)`
(kind `stepOther`, never coalesces); `inverse`, `mutation`, `overlay` and `touched` gain the reminder
maps. `apply` updates `s.reminders` after the store, then `s.kickReminders()`.

Scheduler (`watchReminders`, one goroutine on a background ctx, started by the first watcher and
stopped by the last, exactly like `watchDay`): lock; `due` = active reminders with `At <= Now` sorted
by (At, task id); watchers whose channel (buffer 64) is still full are **dropped and closed** first
(connectapi ends the stream with ABORTED, `notify` logs at Warn and re-watches); then at most
`min(free slots)` across the remaining watchers are consumed in one unrecorded `apply` and sent, so
nothing consumed is ever lost; leftovers stay stored and the scheduler re-checks after
`reminderDrain` (100 ms); with no watcher left nothing is consumed. Each run has its own kick
channel (round-1 fix FX-1, PRAC-2); unlock; then
`waitFor(ctx, min(next-Now, reminderCheck), kick)`. A store failure keeps the reminders and retries
at the next wake. Undo/redo of a reminder step restoring an instant in the past makes it due at once
(AC-8/9 rule, also for undoing a Clear).

Go, adapter (`internal/adapter/notify/notify.go`):
```go
// Reminders is what the adapter needs from the core (core.Planner satisfies it).
type Reminders interface {
	WatchReminders(ctx context.Context) <-chan core.DueReminder
	Subscribe(ctx context.Context) <-chan core.ChangeEvent
	SetReminder(ctx context.Context, cmd core.SetReminder) (core.Result, error)
}

// Notification is one OS notification. ID is the task ID, so a newer one replaces an older one.
// The shell's Notifier attaches the "reminder" category (the snooze actions) to every one.
type Notification struct {
	ID    string
	Title string // "Untitled task" for a blank title
	Body  string // "Was due 09:00" / "Was due Mon 09:00" when late, else ""
	Day   string // the task's day, "2026-12-01", for the click (reveal)
}

// Notifier is the OS notification port.
type Notifier interface {
	Authorize() (bool, error) // asks on first use, then answers without asking
	Send(n Notification) error
	Withdraw(id string)
}

// Response is a user's answer to a notification: a click (Open) or a snooze choice.
type Response struct {
	TaskID string
	Open   bool
	Snooze domain.Snooze // zero when Open
}

// ShellClient is the client ID of changes the shell makes (snoozes).
const ShellClient core.ClientID = "dayplan.shell"

// Run delivers due reminders until ctx ends: Send each DueReminder, and Withdraw a delivered
// notification whose task was completed or removed. Authorize runs once (sync.Once) in its own
// goroutine, started when a change event first shows an active reminder (the user set one) or
// by the first due reminder; it never blocks the loop (the OS prompt can stay open for minutes),
// and Send doesn't wait for it. When the Subscribe or WatchReminders channel closes while ctx is
// live (the core dropped a slow consumer), Run logs at Warn and resubscribes with bounded backoff
// (100 ms doubling to 5 s, reset after a successful resubscribe). Errors are logged at Warn (task
// ID only) and never retried.
func Run(ctx context.Context, r Reminders, n Notifier, clock core.Clock, log *slog.Logger)

// Respond applies a snooze through SetReminder at domain.SnoozeAt(clock.Now(), resp.Snooze)
// (errors logged at Debug and dropped: the task is done or gone). Open is the shell's to handle
// (reveal); Respond ignores it.
func Respond(ctx context.Context, r Reminders, clock core.Clock, resp Response, log *slog.Logger)

// Body is the notification body for a due reminder at now.
func Body(d core.DueReminder, now time.Time) string
```
connectapi's `WatchReminders` handler calls `planner.WatchReminders(ctx)` (registration is synchronous)
and then sends the empty opening message before forwarding, so a client that has read the first
message is registered.

Category `reminder` with actions `snooze-10m` "10 minutes", `snooze-1h` "1 hour", `snooze-tomorrow`
"Until tomorrow"; macOS shows them under the alert's Options menu. The action-ID ↔
`domain.Snooze` mapping lives in `main.go` (Wails strings stay in the shell). notify unit tests cover a
slow Authorize (the fake blocks), closed Subscribe/WatchReminders channels (resubscribe), Send errors,
the blank title, and Withdraw on complete and on remove.

Shell ↔ UI events (Wails custom events; window/shell concerns only, never task data beyond an id/day):
| Event | Direction | Payload | Meaning |
|-------|-----------|---------|---------|
| `shell:ready` | UI → Go | — | The UI mounted; Go flushes a reveal kept from a launch-by-click |
| `reveal` | Go → UI | `{id: string, day: "YYYY-MM-DD"}` | Show this task (notification click) |
| `notifications:check` | UI → Go | — | The picker opened; Go answers with the status |
| `notifications:status` | Go → UI | `{allowed: boolean}` | Current permission (also pushed after Authorize) |
| `notifications:settings` | UI → Go | — | Open System Settings → Notifications for dayplan |

TypeScript:
```ts
// ui/src/lib/shell.ts
export interface ShellBridge {
  onReveal(cb: (r: { id: string; day: Date }) => void): () => void;
  notificationsAllowed(cb: (allowed: boolean) => void): () => void; // pushes status updates
  checkNotifications(): void;
  openNotificationSettings(): void;
  ready(): void;
}
export function wailsShell(): ShellBridge;   // @wailsio/runtime Events; rejected promises caught
export function fakeShell(): ShellBridge & { reveal(id: string, day: Date): void; setAllowed(a: boolean): void };

// ui/src/lib/time.ts
export type QuickChoice = { key: "hour" | "later" | "tomorrow" | "week"; label: string; at: Date };
export function quickChoices(now: Date): QuickChoice[]; // "later" only before 17:00; "week" = next Monday 09:00
export function shortTime(d: Date): string;             // "09:00" (locale, 2-digit)
export function reminderLabel(at: Date, today: Date): string; // "15:00" | "Tue 09:00" | "Dec 8, 09:00"
export function isSoon(at: Date, now: Date): boolean;   // within the next hour
export function combine(day: Date, hhmm: string): Date; // local date + "HH:MM"
export const TOMORROW_MORNING = 9;                      // mirror of domain.TomorrowMorning

// ui/src/lib/stores/tasks.svelte.ts
setReminder(id: string, at: Date): void;   // optimistic op kind "setReminder"
clearReminder(id: string): void;           // optimistic op kind "clearReminder"
reminderOf(id: string): Date | undefined;  // the task's active reminder (undefined when done)
// UndoMirror: task-state predictions (undo/redo of any non-reminder op) keep the task's CURRENT
// remindAt and never restore it from the step; only setReminder/clearReminder steps predict
// reminder changes (mirrors the core, where reminders aren't part of task steps).

// ui/src/lib/view.svelte.ts
reveal(id: string, day: Date): void; // list mode, focus the shown day, pendingReveal = id
pendingReveal: string | null;        // TaskList selects + scrolls once the task is in the store
```
Components: `ReminderPopover { store, task, anchor, shell, onclose }` (wraps `Popover`; the
2×2 chips are a `role="listbox"` grid owning focus with `aria-activedescendant`; ←/→/↑/↓ move, Enter
or `1`–`4` pick, Backspace removes, Esc via Popover; `MiniCalendar { month, selected, min, onpick }`
built on `monthGrid`; a `<input type="time">` with −15/+15 buttons; "Set" disabled until the
combined instant is in the future), and in `TaskRow` a new prop `onreminder()` plus `reminder?: Date`
and `now` for the chip.

## API design

```proto
// SetReminder sets the reminder of an unfinished task to remind_at, replacing any reminder it
// has. Setting the same instant changes nothing (unchanged revision, no undo step). Undoable.
// Errors: INVALID_ARGUMENT when remind_at is not after the current minute; NOT_FOUND for an
// unknown or deleted task; FAILED_PRECONDITION for a completed task.
rpc SetReminder(SetReminderRequest) returns (SetReminderResponse) {
  option (google.api.http) = {
    post: "/v1/tasks/{task_id}:setReminder"
    body: "*"
  };
}

// ClearReminder removes a task's reminder. On a completed task it also drops the reminder that
// un-completing the task would restore. Clearing a task that holds no reminder at all changes
// nothing (unchanged revision, no undo step). Undoable. Errors: NOT_FOUND for an unknown or
// deleted task.
rpc ClearReminder(ClearReminderRequest) returns (ClearReminderResponse) {
  option (google.api.http) = {
    post: "/v1/tasks/{task_id}:clearReminder"
    body: "*"
  };
}

// WatchReminders streams reminders as they come due. The first message has no reminder: it
// confirms the subscription is live. While at least one client watches, the server consumes each
// due reminder once (the task's reminder is removed and the change is published on WatchChanges)
// and sends it to every watcher at that moment; reminders that came due while nobody watched are
// sent when the first watcher arrives, marked late. Watching consumes reminders, so only a
// deliverer (the desktop shell) should watch. Not resumable. A watcher still 64 reminders behind
// is dropped with ABORTED before anything more is consumed (watch again); a sole watcher misses
// nothing, while with several a dropped one misses what the others received meanwhile.
rpc WatchReminders(WatchRemindersRequest) returns (stream WatchRemindersResponse);

// SetReminderRequest asks to set a task's reminder.
message SetReminderRequest {
  // client_id scopes undo history and change echoes; 1..64 characters.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // task_id is the task to remind about (canonical UUID).
  string task_id = 2 [(buf.validate.field).string.uuid = true];
  // remind_at is when to remind, kept to the minute (seconds are dropped). Must be after the
  // current minute and no later than 9999-12-31T23:59:00Z.
  google.protobuf.Timestamp remind_at = 3 [
    (buf.validate.field).required = true,
    (buf.validate.field).timestamp.lte = {seconds: 253402300740}
  ];
}
// SetReminderResponse carries the task with its reminder and the revision of the change.
message SetReminderResponse {
  // task is the task after the change; task.remind_at is set.
  Task task = 1;
  // revision is the change's revision (the current one for a no-op).
  uint64 revision = 2;
}
// ClearReminderRequest asks to remove a task's reminder.
message ClearReminderRequest {
  // client_id scopes undo history and change echoes; 1..64 characters.
  string client_id = 1 [(buf.validate.field).string = {min_len: 1, max_len: 64}];
  // task_id is the task whose reminder to remove (canonical UUID).
  string task_id = 2 [(buf.validate.field).string.uuid = true];
}
// ClearReminderResponse carries the task without a reminder and the revision of the change.
message ClearReminderResponse {
  // task is the task after the change; task.remind_at is unset.
  Task task = 1;
  // revision is the change's revision (the current one for a no-op).
  uint64 revision = 2;
}

// WatchRemindersRequest has no fields.
message WatchRemindersRequest {}
// WatchRemindersResponse is one message of the WatchReminders stream.
message WatchRemindersResponse {
  // reminder is the reminder that came due; unset on the first message, which confirms the
  // subscription is live.
  DueReminder reminder = 1;
}
// DueReminder is a reminder that came due and was consumed.
message DueReminder {
  // task_id is the task the reminder belongs to.
  string task_id = 1;
  // title is the task's title when the reminder came due.
  string title = 2;
  // day is the task's own day (a carried-over task shows on today).
  google.type.Date day = 3;
  // remind_at is the reminder's time.
  google.protobuf.Timestamp remind_at = 4;
  // late is true when it was sent a minute or more after remind_at.
  bool late = 5;
}

// In Task:
  // snoozed_until is deprecated and never set.
  google.type.Date snoozed_until = 9 [deprecated = true];
  // remind_at is the task's pending reminder, unset when it has none or is completed; removed
  // once delivered (consumed). Output only; ignored in requests. Set it with SetReminder.
  google.protobuf.Timestamp remind_at = 16;
```

| RPC | HTTP | Errors | Permission |
|-----|------|--------|------------|
| SetReminder | POST `/v1/tasks/{task_id}:setReminder` | INVALID_ARGUMENT (past, malformed), NOT_FOUND, FAILED_PRECONDITION (completed) | local (none) |
| ClearReminder | POST `/v1/tasks/{task_id}:clearReminder` | INVALID_ARGUMENT (malformed), NOT_FOUND | local |
| WatchReminders | stream, no binding | ABORTED (fell 64 behind) | local |

Service header comment gains a bullet: "Reminders are instants (google.protobuf.Timestamp) kept to
the minute; delivered ones are consumed."

Compatibility: all additive; `[deprecated = true]` on field 9 is not a `buf breaking` change (FILE
rules). `make breaking` expected clean (verified by the API reviewer on a scratch copy: FILE and WIRE_JSON
clean; `buf lint` and `buf format` clean with these rules) (the past-time check is core-only: protovalidate's `gt_now` uses the
wall clock, not the core's `Clock`).

## Data model & migrations
Migration `NNNN_reminders.sql` (next free number at build time; subtasks holds 0003 on its branch,
scheduling plans one too):
```sql
CREATE TABLE reminders (
  task_id   TEXT PRIMARY KEY REFERENCES tasks(id),
  remind_at INTEGER NOT NULL  -- Unix ms UTC
) STRICT;
```
`snoozed_until_day` stays in the schema (never edit a shipped migration; dropping it buys nothing and
risks the SQLite version); the store stops reading and writing it. Round-trip tests in `store_test.go`
(upsert, replace, remove, a deleted task's reminder loads).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|-----------|--------|------------------------|---------------|
| Separate per-task entity persisted with tasks | **Reuse** (pattern) | links: `Store.LoadLinks`, `Mutation.Link*`, step maps, `overlay` (`undo.go:151`, generic) | Same shape; `overlay` works for `map[ID]*Reminder` unchanged |
| Derived read state on every read path | **Extend** | `core.Relations` + `Service.relations` (`links.go:121`) | Adding `Reminder` gives results, snapshot, related, events and undo answers for free |
| Background work only while watched | **Reuse** (pattern) | `WatchPendingCount`/`watchDay` (`pending.go`) | ADR 0016 rule kept; no lifecycle API |
| Capped timer loop | **Extract** | `waitFor` from `pending.go:112-128` into `internal/core/wait.go`; `watchDay` migrates | Second copy otherwise |
| Test clocks | **Extract** | `internal/testutil` `Fixed`/`Settable`; migrate `core/planner_test.go`, `core/pending_test.go`, `connectapi/bench_test.go`, `harness` (`SettableClock` becomes an alias/wrapper), `test/e2e/server` `testClock` | Conventions' pending duty: "the next feature that needs a test clock extracts…" |
| Shell adapter behind a port | **Reuse** (pattern) | `dockbadge` (`Badge`, `Run`, fake in tests) | Same idiom: plain port, `main.go` impl, Warn logging |
| Anchored popover | **Reuse** | `Popover.svelte`, `placePopover` | Tenet 2; one popover look |
| Listbox with active descendant | **Reuse** (pattern) | `LinkPopover` (`move()`, `keepFocus`, li/active CSS) | Same keyboard model |
| Month grid | **Reuse** | `monthGrid`/`startOfWeek` (`day.ts`) | MiniCalendar is a smaller rendering of the same grid |
| Row glyph button | **Reuse** | Row glyph button idiom (`TaskRow`) | Chip and bell are row buttons (`tabindex=-1`, stopPropagation, title with shortcut) |
| Optimistic op | **Extend** | `TaskStore.#intent` + `UndoMirror` | New kinds `setReminder`/`clearReminder`, never merging |
| Footer hints | **Reuse** | `Hints` | Add `r` |
| Prediction mirrors | **Extend** (conventions list) | `reminderOf` ↔ core active rule (live, unfinished); `TOMORROW_MORNING`/`quickChoices` "tomorrow" ↔ `domain.TomorrowMorning`; UndoMirror reminder rule ↔ reminder steps | Listed in conventions' prediction mirrors in the learn phase; cross-checked tests pin Go-computed values (`SnoozeAt` tomorrow vs `quickChoices` tomorrow) |
| Reactive time | **New** | `Minute` (`minute.svelte.ts`) | `Today` ticks per day only; a separate minute ticker keeps `Today` cheap |
| Shell → UI channel | **New** | `ShellBridge` (`shell.ts`) | No Go→UI channel exists; behind a seam like `FitWindow` so tests fake it |
| Notification delivery | **New** | `notify` adapter + `Notifier` port | Nothing similar |
| Select/expand of unknown IDs | **Extend** (pending duty) | `TaskList`/`CalendarGrid` `select`/`expand` ignore IDs not in `store.tasks`; drop TaskRow's blank-title guard | Conventions' "Do NOT imitate": the next feature touching row selection does it; reveal selects by ID |
| e2e notification observation | **Reuse** (pattern) | e2e server `/__e2e/reports` pattern | `/__e2e/notifications` mirrors it |
| Acceptance helpers | **Extend** | `harness/helpers.go`: add `SetReminder`, `ClearReminder`, `WatchReminders` → `ReminderWatcher.Next`, `Reminder(task)`; reuse `Add`, `Complete`, `Uncomplete`, `Remove`, `Undo`, `Redo`, `Move`, `Watch`, `SnapshotRange`, `NewStack`/`Restart`, `NewClientWith`/`NewSettableClock` | Generic helpers go to the harness (learnings: extractions list every helper) |

## Architecture compliance
| Rule (architecture.md) | How this design honors it |
|------------------------|---------------------------|
| domain imports nothing | `reminder.go` uses `time` only |
| core never imports adapters/stores/api/Wails | Scheduler, commands and the port additions live in core with plain types |
| Stores never import adapters/api/Wails | sqlite only adds a table and port methods |
| Adapters talk to `core.Planner` only, no Wails | `notify` takes a narrow interface satisfied by `core.Service`; Wails strings/types stay in `main.go`. New depguard rule for `internal/adapter/notify`: deny Wails, `internal/store`, `api`, the SQLite driver and other adapters; allow `internal/core`, `internal/domain` and stdlib (dockbadge's stdlib-only rule is stricter because it gets a plain channel) |
| Wails only in `main.go` | notifications service, events, `OnNotificationResponse` all in `main.go` |
| Plain types at every boundary | `DueReminder`, `Notification`, `Response` are plain; proto only in connectapi |
| Single write path `apply` | Set/Clear, undo/redo and the scheduler's consumption all go through `apply` |
| ADR 0016: no background work unless watched; `core.New` side-effect free | The scheduler starts with the first `WatchReminders` watcher and stops with the last |
| UI reaches the core only via the Connect client; Wails runtime only for window concerns | Reminders are read/written through the API. The Wails runtime carries only shell events (reveal a task id, permission status, open settings). The ADR records this as the precise boundary: shell/window events may carry an id to focus, never task data |
| Intent RPCs with `client_id` | `SetReminder`/`ClearReminder` |
| Tenet 5 undo | Set/Clear are undo steps; complete/delete cancel by derivation, undo restores |
| Tenet 9 | Optimistic picker; no wait; perf: one extra button per full row (already rendered controls), hover bell on compact rows rendered only while hovered |

## AC → component map
| AC | Components | Test level |
|----|-----------|------------|
| AC-1 set + watcher sees it | core SetReminder, connectapi, Relations | acceptance |
| AC-2 replace | core | acceptance |
| AC-3 clear, nothing delivered | core, scheduler | acceptance (settable clock + WatchReminders) |
| AC-4 past rejected | domain.ReminderAt, core | unit (domain table) + acceptance |
| AC-5 only unfinished; subtasks ok | core | acceptance (subtask case set up via the API if subtasks merged, else unit test in core named in README) |
| AC-6 undo/redo | undo maps | acceptance + e2e (⌘Z on a picker change) |
| AC-7 move keeps | separate entity | acceptance |
| AC-8 complete cancels / restore / late | derived active rule, scheduler | acceptance |
| AC-9 delete cancels / undo restores | same | acceptance |
| AC-10 delivery at time, title only, consumed | scheduler, notify.Run | acceptance (WatchReminders) + notify unit (fake notifier, "Untitled task") + e2e via `/__e2e/notifications` |
| AC-11 withdraw on complete/delete | notify.Run (Subscribe) | notify unit + e2e |
| AC-12 missed while quit | scheduler first iteration, `Stack.Restart` | acceptance |
| AC-13 missed while asleep | capped wait (`reminderCheck`), Late | core unit (settable clock jump) + acceptance |
| AC-14 click → reveal | main.go, ShellBridge, ViewState.reveal, TaskList | e2e: `fixtures.ts` helper `shellEvent(page, name, data)` calls `window._wails.dispatchWailsEvent({name, data})` (installed by `@wailsio/runtime`), so the production `wailsShell()` receives it; UI→Go emits are caught (they 404 under the e2e server) + human real-app check |
| AC-15 snooze | notify.Respond, domain.SnoozeAt | domain unit + notify unit + e2e (`/__e2e/respond`) + human |
| AC-16 stale actions | Respond error path, reveal fallback | notify unit + e2e |
| AC-17 picker quick choices | `quickChoices`, ReminderPopover | vitest (table incl. Monday, 17:00 boundary) + e2e |
| AC-18 picker keys/mouse, all views | ReminderPopover, TaskList, CalendarGrid, TaskRow | e2e |
| AC-19 custom date & time | MiniCalendar, time field | vitest + e2e |
| AC-20 glyph in list/week/month, disappears | TaskRow chip, Minute | e2e |
| AC-21 permission at first use | notify.Run Authorize-once | notify unit + human real-app check |
| AC-22 notifications off hint | ShellBridge status, ReminderPopover | e2e (`shellEvent(page, "notifications:status", {allowed:false})`) + vitest (`fakeShell`) |
| AC-23 Alerts style default | Info.plist | `make lint` gains `plist-check`: `plutil -extract NSUserNotificationAlertStyle raw` on both plists must print `alert`; plus a human real-app check on a fresh bundle id |
| AC-24 persist across restarts | sqlite + scheduler | acceptance (`Stack.Restart`) |
| AC-25 old snooze retired | proto deprecated, convert | acceptance (field unset) + `make breaking` |

The acceptance README lists every AC with its level; human-only checks (real alert, permission prompt,
Alerts style, click-through, snooze from the alert, launch-by-click) are named as such (learnings:
real-app interaction checks are a human step).

## Security considerations
- Notification content: title only (never notes), task id and day in `userInfo`; the lock-screen
  preview follows macOS settings.
- Responses from the OS are untrusted: the task id is validated as a canonical UUID by the core
  (`SetReminder` path), reveal ids are only looked up in the store; unknown ids fall back to today.
- The settings URL is a fixed constant built from the bundle id in `main.go`, opened with
  `/usr/bin/open`; no user input reaches it.
- Logs carry task ids only (spec Observability), never titles.
- No new network surface; WatchReminders is on the same loopback-only, in-process API.

## Alternatives considered
### OS-scheduled notifications (Wails `Schedule.At`) — rejected
Would deliver while dayplan is quit, but the core couldn't know a reminder was delivered (no consume,
the glyph never goes), cancel/restore on complete/undo would mean mirroring every change into the
OS's pending queue (no list API to reconcile after a crash), late marking is impossible, and tests
would need the OS. Spec makes delivery while quit a non-goal.

### Reminder as a `domain.Task` field — rejected
Undo steps hold whole task values (ADR 0013): undoing an older edit would resurrect a consumed
reminder (a second delivery), and every task step would carry reminder state. A separate entity
scopes undo to reminder intents only.

### Delivery decided in the shell (shell keeps a timer) — rejected
Moves behavior out of the headless core (tenet 13), duplicates the clock logic, and makes AC-10/12/13
untestable through the API.

### A UI ↔ core API for reveal/permission — rejected
Reveal and permission are shell state about this window/app, not planner data; a phone UI would have
its own. Wails events behind a seam keep the core and API free of OS concerns.

### Picker options A and C — rejected by the user (option B v2 chosen); see settled.md.

## Risks & open points
- **Ad-hoc signing and notifications.** The Makefile ad-hoc signs both bundles (`Makefile:218-226`);
  Wails expects that to work, unverified here. Plan slice "shell spike" builds the bundle and sends a
  real notification first; if macOS refuses, the fallback is documented in the ADR (stable
  self-signed identity) and raised to the user before building further.
- **`NSUserNotificationAlertStyle` with UNUserNotificationCenter.** Expected to set the default style to
  Alerts on a fresh bundle id; if it doesn't, AC-23 is downgraded with the user (the app can't force
  it). Verified in the spike with the dev bundle id reset (`tccutil`/fresh id).
- **Launch by click.** Wails has no launch-response buffering; the service is registered and
  `OnNotificationResponse` set before `app.Run()`, and the reveal waits for `shell:ready`. Verified by
  a human on the real app.
- **A slow watcher** (buffer 64 full) is dropped like a `Subscribe` subscriber before anything more is
  consumed; consumption never exceeds the remaining watchers' free space, so a sole watcher (the
  shell) misses nothing; the drop is visible (ABORTED / closed channel → Warn log) and `notify`
  re-watches. Documented on the RPC (round-1 fix FX-1).
- **Redo/undo restoring a past reminder** delivers it again (late); this is the AC-8/9 rule applied
  consistently, accepted.
- **Hover bell on compact rows** is rendered on pointerenter only, so month cells keep their mount
  cost (conventions: don't render what the layout hides).
- `design.md`'s compact-row rule ("only the priority dot") changes: compact rows also show the reminder
  chip. Docs updated in the UI slice.
- Coordination: subtasks (migration 0003, TaskRow), priority-marker and scheduling (TaskRow glyphs,
  date popover on `Popover`), markdown-notes (ADR 0022/0023). Re-check ADR and migration numbers at
  build time; base sync after the plan gate (origin/main moved to `d0e8f45`, which touches TaskRow's
  notes glyph).

- **UI ↔ shell boundary (ARCH-1):** reveal fits "window concerns"; the permission status/settings
  events widen the confirmed rule (architecture.md: Wails runtime only for window concerns). Asked
  of the user at the design gate; the fallback if declined is a small API surface for permission
  state (rejected above because the core would learn OS state).
- **Wails service startup:** a failing registered service aborts `app.Run`; the shell wraps it so a
  notifications failure degrades to "notifications off" and the app still launches (spike checks it).

## Proposed ADRs
**NNNN-reminders-and-notifications** (number = next free across main and sibling branches at writing
time, currently ≥ 0024):
1. Reminders are a separate entity per task, persisted beside tasks, active only while the task is
   live and unfinished; only reminder intents are reminder undo steps.
2. The core schedules and consumes reminders at most once, only while `WatchReminders` is watched
   (extends ADR 0016); delivery is the shell's, through the `notify` adapter's `Notifier` port.
3. The UI ↔ shell boundary (refines the "Wails runtime only for window concerns" rule): Wails events
   may carry shell facts (a task id/day to reveal, notification permission), never planner data; the UI
   reaches them only through `ShellBridge`.
4. "Snooze" means re-notifying a reminder; the day-level `snoozed_until` is deprecated and unused.
