# Design: Android task detail (rename, notes, subtasks, links, repeat, reminders)
Spec: ./spec.md · Exemplars: android-calendar `d046b2f` (#81) for a new core view stream + Android screen;
android-editing `a973567` (#77) for new pending-edit kinds.

## Overview
The detail is one more **screen view** (ADR 0039): a new core latest-value stream, `WatchTask(task_id)`, built
on the shared `watchView[V]` (ADR 0044). It sends one task with everything the detail shows: the notes body, the
live subtasks, the task at the other end of each link (title, phase, day), its series and reminder, and an
in-band `deleted` flag. The phone renders it and predicts its own pending edits on it, the same way Today
predicts on `WatchDay`. Every write is an existing planner RPC: `UpdateTask`, `AddTask` with a parent,
`DropTask` inside the parent, `DeleteTask`, `LinkTasks`/`UnlinkTasks`, `SearchLinkCandidates`,
`SetRecurrence`/`StopRecurrence`, `SetReminder`/`ClearReminder`. These go through the existing `Pending` →
`EditWriter` path, with seven new `Edit` kinds. The time rules for reminder presets move into the Go domain
and the bridge (as `SnoozeAt` did in ADR 0042), so there is no Kotlin copy of them. Rendering notes is
presentation: Kotlin uses commonmark-java to build Compose text. Toggling a task-list line changes stored
text, so that rule moves into the Go domain behind the bridge (`ToggleTaskLine`), shared with `markdown.ts`
through a fixture; only the allowed-link-scheme check (presentation) stays in Kotlin. In `today/`, the action
sheet goes away: its controls move into the detail, which a tap on a row opens. Every detail intent reads its
task from the task view (not from the shown day), so a linked task on another day is fully editable. A back
stack of task ids follows links. With the detail open, two views (day/week and task) settle the one `Pending`;
each view predicts only the edits it hasn't confirmed yet.

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, existing = grey.
```mermaid
flowchart LR
  classDef new fill:#fde3d7,stroke:#F2541B,stroke-width:2px
  classDef changed fill:#fff,stroke:#F2541B,stroke-dasharray:5 3
  classDef existing fill:#eee,stroke:#999
  subgraph api["api/ (contract)"]
    P["planner.proto: WatchTask + messages"]:::changed
  end
  subgraph domain["internal/domain"]
    RP["reminder.go: ReminderPreset, Presets(now)"]:::changed
    MD["notes.go: ToggleTaskLine(md, line)"]:::new
  end
  subgraph core["internal/core"]
    TV["taskview.go: TaskView, WatchTask"]:::new
    W["watch.go: watchView[V]"]:::existing
  end
  subgraph adapter["internal/adapter/connectapi"]
    S["server.go / convert.go: WatchTask"]:::changed
  end
  subgraph bridge["mobile/bridge"]
    BP["presets.go: ReminderPresets, ToggleTaskLine"]:::new
  end
  subgraph android["android/ today/ + core/"]
    D["TaskDetail.kt (screen)"]:::new
    DM["DetailModel.kt (stack, stream, intents)"]:::new
    PD["Pending.kt / Predict.kt: new Edit kinds, predictDetail"]:::changed
    NM["Notes.kt (commonmark → AnnotatedString, allowedLink)"]:::new
    TC["TaskControls.kt (status, priority, move, delete; from TaskSheet)"]:::changed
    VM["TodayViewModel.kt"]:::changed
    CH["core/CoreHandle.kt: reminderPresets, toggleTaskLine"]:::changed
    GC["core/GoCore.kt (impl)"]:::changed
  end
  TV --> W
  S --> TV
  BP --> RP
  BP --> MD
  DM -->|"watchTask (Connect over bridge)"| S
  DM --> PD
  VM -->|"creates with EditSink (its edit())"| DM
  D --> DM
  D --> NM
  D --> TC
  DM --> CH
  GC -.->|implements| CH
  GC --> BP
```

Interfaces and implementations.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +WatchTask(ctx, id string) (<-chan TaskView, error)
  }
  class Service
  Service ..|> Planner
  class TaskView {
    +Revision uint64
    +Deleted bool
    +Task domain.Task
    +Relations Relations
    +BlockedByPrereq bool
    +Subtasks []DayTask
    +Related []domain.Task
    +Series []domain.Series
  }
  Service --> TaskView : builds via watchView
  class CoreHandle {
    <<interface>>
    +reminderPresets(nowMillis Long, zone String) ReminderPresets
    +toggleTaskLine(md String, line Int) String
  }
  class GoCore
  class FakeCore
  GoCore ..|> CoreHandle
  FakeCore ..|> CoreHandle
  class DetailModel {
    +stack StateFlow~List~String~~
    +detail StateFlow~DetailUi?~
    +open(id) / follow(id) / back() Boolean
    +setStatus(id, status, note?) / cycle(id) / setPriority(id, p) / moveToDay(id, day) / delete(id)
    +reorderSubtask(id, above, below) / toggleChecklist(id, line)
    +rename(id, title) / notes(id, text, session) / addSubtask(parent, title)
    +link(id, other, kind) / unlink(id, other) / search(id, query)
    +setRepeat(id, rule) / stopRepeat(id) / setReminder(id, at) / clearReminder(id)
  }
  class EditSink {
    <<interface>>
    +edit(edit Edit, send suspend fn) Unit
  }
  class TodayViewModel
  TodayViewModel ..|> EditSink
  DetailModel --> EditSink
  DetailModel --> CoreHandle
  DetailModel --> Pending
  class Edit {
    <<sealed>>
  }
  class Rename
  class Notes
  class AddSub
  class Link
  class Unlink
  class Repeat
  class Remind
  Rename ..|> Edit
  Notes ..|> Edit
  AddSub ..|> Edit
  Link ..|> Edit
  Unlink ..|> Edit
  Repeat ..|> Edit
  Remind ..|> Edit
```

Main flow (AC-1, AC-5) and failure (AC-21):
```mermaid
sequenceDiagram
  actor U as User
  participant S as TodayScreen / TaskDetail
  participant M as DetailModel
  participant V as TodayViewModel.edit (EditSink)
  participant P as Pending + Predict
  participant E as EditWriter
  participant C as Core (bridge, WatchTask)
  U->>S: tap row T
  S->>M: open(T)
  M->>C: WatchTask(T) (keptStream)
  C-->>M: TaskView(T, notes, subtasks, related, series, revision)
  M-->>S: DetailUi = predictDetail(view, pending)
  U->>S: type in notes
  S->>M: notes(T, text, session) (debounced 300 ms)
  M->>V: edit(Edit.Notes, UpdateTask)
  V->>P: add (replaces same session's earlier one); ends any Undo offer
  M-->>S: next frame shows predicted text
  V->>E: UpdateTask(notes, edit_session)
  alt accepted
    E-->>V: revision r
    V->>P: answered(edit, r)
    C-->>M: TaskView at ≥ r (detail stops predicting it)
    Note over P: dropped once every live view (day/week and task) is at ≥ r
  else refused (NOT_FOUND / FAILED_PRECONDITION / INVALID_ARGUMENT)
    E-->>V: error
    V->>P: drop edit
    V-->>S: Notice.Failed(reason) and the core's state
  end
```

Deleted while open (AC-20):
```mermaid
sequenceDiagram
  participant O as Other client (sync)
  participant C as Core WatchTask(T)
  participant M as DetailModel
  participant S as TaskDetail
  O->>C: DeleteTask(T) merged
  C-->>M: TaskView{deleted: true, revision}
  M->>M: pop T from stack (and any entries for T)
  M-->>S: close (or previous detail) + Notice.TaskDeleted
```

Detail back stack:
```mermaid
stateDiagram-v2
  [*] --> Closed
  Closed --> Open1: tap row / long-press release
  Open1 --> OpenN: tap link / open subtask (push)
  OpenN --> OpenN: tap link (push)
  OpenN --> OpenN: Back / deleted elsewhere (pop to N-1, N > 2)
  OpenN --> Open1: Back / deleted elsewhere (pop, N = 2)
  Open1 --> Closed: Back / Delete / deleted elsewhere / notification tap
  OpenN --> Closed: Delete (shown task) / notification tap (clear stack)
```

## Visual design
**Chosen: option B, Full page** (user, 2026-12-22), from the 3-option prototype (`design-options.html`, a private
Artifact: https://claude.ai/artifact/X4ux4Eyd2h4P9rEvqzfEyx). Options A (a growing sheet) and C (an inline
expansion) were not chosen.
- **Form.** A full-screen page slides in over the list (instant with reduced motion). It has a Sync-screen app
  bar: 56 dp, a round 48 dp Back with `Glyphs.Back`, and the task's day as the 20 sp title. Below it is the
  title as a 22 sp editable field, then the sections as surface cards (14 dp radius) on `background`, in the
  spec's order. Following a link or opening a subtask pushes another page with a slide; Back pops one page.
  The list behind keeps its day and scroll position.
- **Status.** One chip shows the current status (its `StatusCheck` glyph and name). A tap unfolds the list of 7
  in place, with the note field for Feedback, Review, Follow-up and Blocked. A pick folds it again. Priority is
  the existing segmented control.
- **Notes.** Rendered card. A tap edits the raw text in place, and a faint "Saved" shows while an autosave
  settles.
- **Subtasks.** A tap on a subtask row opens its detail, as in the day list. A pencil renames it in place. Each
  row has a check, drag to reorder (android-polish's lifted card and landing line), swipe right for Done and
  swipe left for Delete with Undo, and an "Add subtask" line at the end.
- **Links, Repeat, Reminder.** Cards as in the prototype. The editors (link picker, repeat kinds, reminder
  presets plus month grid plus 24 h time) unfold in place inside their card. The quiet "won't notify" note
  sits in the Reminder card.
- **Move to day… and Delete.** The last card. These are the sheet's rows (`TaskControls`).
- **Tenets.** B gives up the list's context while open (the page covers it). In exchange it has room for
  every editor, the keyboard never fights the layout, and link chains map one to one onto system Back. A
  status change takes 2 taps (chip, then pick). This is accepted for the room it gains.

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `planner.proto` `WatchTask`, `WatchTaskRequest`, `WatchTaskResponse` | api | changed (additive) | The task view stream |
| `internal/core/taskview.go` `TaskView`, `(*Service).WatchTask`, `taskView`, `sameTaskView` | core | new | Builds the view under `mu` on `watchView`; a missing or deleted task is the in-band `Deleted` view from the first message |
| `internal/core/core.go` `Planner.WatchTask` | core | changed | Port doc |
| `internal/adapter/connectapi` `WatchTask`, `taskViewToProto` | adapter | changed | Validate, forward, convert (notes kept, unlike the day view) |
| `internal/domain/reminder.go` `ReminderPreset`, `Presets(now)` | domain | changed | The quick-choice instants (In 1 hour, Later today < 17:00 → 18:00, Tomorrow 09:00, Next week Mon 09:00) |
| `internal/domain/notes.go` `ToggleTaskLine(md, line)` | domain | new | The task-list toggle rule (literal port of `markdown.ts:69-93` `toggleTask`, its `TASK_LINE`), pure |
| `mobile/bridge/presets.go` `ReminderPresets(nowMillis, zone)`, `notes.go` `ToggleTaskLine(md, line)` | bridge | new | gomobile-friendly: `*Presets{Hour, Later, Tomorrow, Week int64}` (0 = not offered); unknown zone falls back to `time.Local` as `SnoozeAt` does |
| `ui/src/lib/time.ts` `quickChoices` | ui | unchanged code, new fixture test | Reads `test/fixtures/reminder-presets.json`, as Go does |
| `test/fixtures/reminder-presets.json`, `test/fixtures/notes.json` | fixtures | new | Shared cases: presets (Go, TS); toggle (Go, TS, and Kotlin's render line map) + link schemes (Kotlin, TS's stricter-or-equal check) |
| `android/.../core/CoreHandle.kt` (+ `ReminderPresets` data class), `GoCore.kt`, `FakeCore` | android core/ | changed | `reminderPresets`, `toggleTaskLine` seams (GoCore maps the bridge struct; 0 → null) |
| `today/DetailModel.kt` | android today/ | new | Back stack of ids, `watchTask` keptStream (`flatMapLatest` on the top id; an id with a pending `Add`/`AddSub` subscribes only once that edit is answered), `DetailUi` = `predictDetail(view, pending)`, **every** intent of the detail (status, cycle, priority, move to day, delete with Undo, subtask check/reorder/delete/add/rename, rename, notes, checklist toggle, links, repeat, reminder), each reading its task from the predicted task view and using the task's own day for `Move`/`Delete`/`Restore`; Delete clears the whole stack before it is sent, so the own delete's later `deleted` view never shows `TaskDeleted` (the Undo snackbar shows instead); sends through an injected `EditSink` (TodayViewModel's `edit()`); notes autosave (300 ms debounce, `edit_session` per focus, flush on leave), link search (debounced, `SearchLinkCandidates`), presets |
| `today/DetailUi.kt` | android today/ | new | `DetailUi`, `LinkGroupUi`, `SubtaskUi`, `RepeatUi`, `ReminderUi` (formatted strings: `cadenceText`, `reminderWhen`) |
| `today/TaskDetail.kt` | android today/ | new | The full-page composable (option B): app bar, title, section cards, push/pop slide (none with reduced motion), `BackHandler` pops one step |
| `today/Notes.kt` | android today/ | new | `renderNotes(md): RenderedNotes` (commonmark-java + GFM task lists + autolink → `AnnotatedString`; headings, emphasis, lists, code, quotes, links with `LinkAnnotation` for http/https/mailto only; each checkbox mapped to its source line, numbered as `ToggleTaskLine`), `allowedLink(url)` (presentation). The toggle itself is `CoreHandle.toggleTaskLine` |
| `today/RepeatEditor.kt`, `ReminderEditor.kt`, `LinkPicker.kt`, `TimeField.kt` | android today/ | new | The editors. `ReminderEditor` reuses `MonthGrid` (extended with a `min` day and no count marks) |
| `today/TaskControls.kt` | android today/ | changed (moved from `TaskSheet.kt`) | `StatusOption`, `NoteField`, `PriorityChoice`, the Move-to-day and Delete rows, made `internal`; `TaskSheet.kt` is deleted |
| `today/Swipe.kt` | android today/ | new (extracted from `TodayScreen.kt`) | `SwipeState`, `SwipeBackground`, the commit logic, shared by rows and detail subtasks |
| `today/Pending.kt`, `Predict.kt` | android today/ | changed | New `Edit` kinds plus `predictDetail`; `predict`/`predictTask` learn rename/links/reminder/repeat/add-sub so rows also show them on the next frame. **Two-view settling:** each entry keeps its answer revision; a view predicts only entries unanswered or answered after that view's revision (`pendingFor(viewRevision)`); an entry is dropped once every live view (day/week, and the task view while the detail is open) has reached its revision. `lastRevision` is tracked per view, never moved backwards. `Edit.Delete`/`Restore` snapshots are built from the task view's `DayTask` too |
| `today/Labels.kt`, `EntryBar.kt` | android today/ | changed | `reminderWhen` (port of `time.ts:91`); `singleLine` fixed to count code points (`takeCodePoints`), used by every title input (entry bar, detail title, subtask rename, "Add subtask") |
| `today/TodayViewModel.kt` | android today/ | changed | Implements `EditSink` (its existing `edit()`, which ends the delete Undo offer on any edit, notes autosave included, per ADR 0041) and creates `DetailModel`; reports which views are live to `Pending`. `Notice.TaskDeleted`. `revealOnToday` clears the detail stack |
| `today/TodayScreen.kt` | android today/ | changed | Row tap / long-press release → `detail.open(id)`; renders `TaskDetail`; sheet state removed |
| `shell/MainActivity.kt` | android shell/ | unchanged | `ReminderAccess` as is (a reminder set in the detail makes `next` non-null → the existing prompt fires; verified by AC-17's device test); the reveal already reaches `revealOnToday` |
| `android/app/build.gradle.kts`, `libs.versions.toml` | build | changed | `org.commonmark:commonmark`, `-ext-gfm-tasklist`, `-ext-autolink` (pinned, current at build time) |
| `docs/adr/0045-android-task-detail.md` | docs | new | Task view stream (in-band deletion, bounded by one task's fan-out: amends ADR 0039's cap clause), presets and checklist toggle in the domain behind the bridge, Kotlin notes rendering, two-view settling of `Pending` (amends ADR 0041's single-view rule) |

## Interfaces & contracts

Go core (`internal/core/core.go`, `taskview.go`):
```go
// TaskView is the view of one task for a detail screen.
type TaskView struct {
	// Revision is the revision of the latest change the view includes.
	Revision uint64
	// Deleted is true when the task is deleted (or doesn't exist any more); every field but Revision is then zero.
	// The stream keeps running: an undo or a sync merge that revives the task sends it again.
	Deleted bool
	// Task is the task with its notes body.
	Task domain.Task
	// Relations are its links, blocked state and reminder (core.Relations); the series is in Series.
	Relations Relations
	// BlockedByPrereq is true when an unfinished prerequisite blocks it (as DayTask).
	BlockedByPrereq bool
	// Subtasks are its live subtasks in (rank, id) order, completed ones included, as WatchDay's
	// DayTask (notes omitted, HasNotes and BlockedByPrereq set) so rows and the detail agree.
	Subtasks []DayTask
	// Related are the live tasks at the other end of its links (any day, notes omitted), one per
	// distinct task, in Task links order.
	Related []domain.Task
	// Series are the live series of the task and of the related tasks, each once (as Snapshot).
	Series []domain.Series
}

// WatchTask streams the view of task id (see TaskView) with WatchDay's semantics: the current view
// first, then the latest whenever a commit changes it (apart from Revision). A slow reader is never
// dropped. ErrInvalid for a malformed id. A task that doesn't exist or is deleted is the in-band Deleted
// view, from the first message on (no subscribe-time NOT_FOUND: keptStream can't see error codes, and
// there's no check-then-prime gap). The channel is closed when ctx is done.
WatchTask(ctx context.Context, id string) (<-chan TaskView, error)
```

Domain (`internal/domain/reminder.go`, `notes.go`):
```go
// ToggleTaskLine flips the GFM task-list checkbox on 0-based source line `line` of md ("- [ ]" ↔ "- [x]",
// any list marker, indentation kept); md unchanged when that line isn't a task item. Literal port of
// ui/src/lib/markdown.ts toggleTask; both read test/fixtures/notes.json.
func ToggleTaskLine(md string, line int) string

type PresetKind int
const (PresetHour PresetKind = iota; PresetLaterToday; PresetTomorrow; PresetNextWeek)
type ReminderPreset struct { Kind PresetKind; At time.Time }
// Presets are the quick reminder choices at now (local zone of now): In 1 hour (+60 min, seconds
// dropped), Later today at 18:00 (only before 17:00), Tomorrow 09:00, Next week (next Monday 09:00;
// 7 days on a Monday). Mirrors ui/src/lib/time.ts quickChoices; both read reminder-presets.json.
func Presets(now time.Time) []ReminderPreset
```

Bridge (`mobile/bridge/presets.go`):
```go
// ReminderPresets returns the four preset instants in Unix millis, in PresetKind order, at nowMillis in
// zone; 0 for a choice not offered (Later today from 17:00). An unknown zone falls back to time.Local,
// as SnoozeAt does.
func ReminderPresets(nowMillis int64, zone string) *Presets // Presets{Hour, Later, Tomorrow, Week int64}
// ToggleTaskLine is domain.ToggleTaskLine for the phone.
func ToggleTaskLine(md string, line int) string
```
Kotlin `core/CoreHandle`: `reminderPresets(nowMillis, zone): ReminderPresets` (data class of four `Long?`,
null = not offered) and `toggleTaskLine(md, line): String`; `GoCore` maps the bridge, `FakeCore` calls a test
double that reads `notes.json`/`reminder-presets.json`.

Kotlin (`today/`):
```kotlin
sealed interface Edit { /* existing … */
  data class Rename(val id: String, val title: String) : Edit
  data class Notes(val id: String, val notes: String, val session: String) : Edit // replaces same id+session
  data class AddSub(val parent: String, val id: String /* temp */, val title: String) : Edit
  data class Link(val id: String, val other: String, val kind: LinkKind) : Edit
  data class Unlink(val id: String, val other: String) : Edit
  data class Repeat(val id: String, val rule: Recurrence?) : Edit          // null = stop
  data class Remind(val id: String, val atMillis: Long?) : Edit            // null = clear
}
interface EditSink { fun edit(edit: Edit, send: suspend (PlannerServiceClientInterface) -> Long) }
// Pending: entries keep their answer revision; each live view settles on its own revision.
fun Pending.pendingFor(view: ViewKey, viewRevision: Long): List<Edit>   // unanswered, or answered > viewRevision
fun Pending.received(view: ViewKey, viewRevision: Long)                 // drop entries every live view has reached
fun Pending.live(views: Set<ViewKey>)                                   // DAY/WEEK and TASK(id) while open
fun predictDetail(view: WatchTaskResponse, edits: List<Edit>): WatchTaskResponse
fun renderNotes(md: String, colors: NotesColors): RenderedNotes  // AnnotatedString + checkbox → source line
fun allowedLink(url: String): Boolean  // http, https, mailto only
fun String.takeCodePoints(n: Int): String
```
Subtask reorder is the existing `Edit.Move` with `Drop(task, day = parent's own day, above, below, parent = P)`
(`DropTask`). Subtask delete is `Edit.Delete` with the snapshot and index taken from the task view's
`subtasks` (existing Undo). A subtask check is `Edit.SetStatus`. A task's own delete, status, priority and
move use the task view's `task` and its own day, so they work for a linked task on any day. A checklist tap
is `Edit.Notes(id, core.toggleTaskLine(notes, line), newSession)`.

## API design
```proto
service PlannerService {
  // WatchTask streams the view of one task for a detail screen: the task with its notes, its live
  // subtasks, the tasks at the other end of its links, its series and reminder. The current view comes
  // first, then the latest whenever any client's change (or a sync merge) changes it; a change that
  // doesn't alter the view sends nothing. A slow reader gets the latest view: the stream is never aborted
  // for falling behind. A task that doesn't exist or is deleted is sent as `deleted`, from the first
  // message on (the stream keeps running, and an undo or a sync merge that brings it back sends it
  // again). It ends when the client cancels or the connection closes.
  // Errors: INVALID_ARGUMENT for a malformed task_id; INTERNAL on an unexpected core failure.
  rpc WatchTask(WatchTaskRequest) returns (stream WatchTaskResponse);
}

message WatchTaskRequest {
  // The task to watch.
  string task_id = 1 [(buf.validate.field).string.uuid = true];
}

// The view of one task. Not paged and not capped: one task with its notes (≤ 100000 characters), its
// subtasks and the other ends of its links (no fixed bound, as Task.links).
message WatchTaskResponse {
  // The revision of the latest change the view includes: compare with a mutation response's revision.
  uint64 revision = 1;
  // True when the task has been deleted; every field except revision is then unset.
  bool deleted = 2;
  // The task, notes included, with its links, reminder and series id.
  Task task = 3;
  // True when an unfinished prerequisite blocks it (as DayTask).
  bool blocked_by_prerequisite = 4;
  // Every live subtask, completed ones included, by (rank, id), as in WatchDay (notes empty, has_notes set).
  repeated DayTask subtasks = 5;
  // Live tasks at the other end of task.links, any day, notes empty, one entry per distinct task, in
  // task.links order.
  repeated Task related = 6;
  // Live repeating series of the task and the related tasks, each once: a task repeats while its
  // series is listed.
  repeated Series series = 7;
}
```
| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| WatchTask | none (server stream, as the other Watch* RPCs) | INVALID_ARGUMENT, INTERNAL | local client (same as every RPC) |

Compatibility: additive only (a new RPC and new messages). `make breaking BREAKING_BASE=origin/mobile` is
expected to be clean. The stale "GetTask reads it" comments on `DayTask` (`planner.proto:1430`) and
`LinkCandidate` (`:1541-1544`) now point at `WatchTask`. Bounds: notes ≤ 100,000 code points. Subtasks and
links are unbounded in the core, but they are a single task's fan-out (no realistic plan has thousands):
ADR 0045 amends ADR 0039's "at most 2000 tasks" clause for entity views, bounded by one task's fan-out.

## Data model & migrations
None. No schema, store or sync-record change.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Live task read | **New** | `WatchTask` on `watchView[V]` (`internal/core/watch.go:47`) | No read gives notes, related tasks and liveness. ADR 0039 says screens read views, and its "later screens add views of their own" |
| Reminder presets | **Extract** (rule into the domain) | `domain.Presets` + `bridge.ReminderPresets`; `time.ts` stays, guarded by the shared fixture | The instant is stored and synced, so there is no Kotlin copy of a time rule (as `SnoozeAt` in ADR 0042). `quickChoices` keeps its code; the fixture keeps Go and TS equal |
| "+1 h" / tomorrow 09:00 | **Reuse** | `domain.SnoozeAt(SnoozeOneHour)`, `TomorrowMorning` (`reminder.go:45-50`) | `Presets` calls them |
| Custom reminder minute rule | **Reuse** | `domain.ReminderAt` (core refuses; UI disables Set when `at ≤ now's minute`) | Same rule |
| Notes rendering | **New** (library) | commonmark-java + GFM task list + autolink → `AnnotatedString` | No Markdown on Android; rendering is UI, not core |
| Checkbox toggle | **Extract** (rule into the domain) | `domain.ToggleTaskLine` + `bridge.ToggleTaskLine`; `markdown.ts toggleTask` stays, guarded by `notes.json` (Go + vitest; Kotlin's line map reads it too) | Its result is stored and synced: no Kotlin mirror of a stored value (learnings, ADR 0042) |
| Link schemes | **New** (presentation) | `Notes.kt allowedLink` (allowlist http/https/mailto) | Presentation only; stricter than the Mac's denylist, as the spec asks |
| Cadence text | **Reuse** | `Labels.kt:52 cadenceText` | Already a port |
| Repeat rule bounds | **Reuse** core validation + UI bounds | Steppers clamp to 1–365 / 1–52 / 1–31, weekly ≥ 1 day | The core validates again (INVALID_ARGUMENT → notice) |
| Reminder label | **Extend** | `Labels.kt` + `reminderWhen` (port of `time.ts:91`) | Presentation |
| Month calendar for a date | **Extend** | `MonthGrid` + `min` day (earlier days disabled) and `marks = false` | Used by Move to day… already |
| Status/priority/move/delete controls | **Reuse** (moved, made `internal`) | `TaskControls.kt` | Unchanged behaviour (AC-2) |
| Swipe on rows | **Extract** | `Swipe.kt` from `TodayScreen.kt` | A second user (detail subtasks) |
| Drag reorder of subtasks | **Reuse** | `listGestures` (`RowGestures.kt:47`), `Edit.Move` + `Drop(parent = P)` | The detail never offers nest or un-nest (`parent` always P); `rowMoves`/`keyboardDrop` give TalkBack Move up/down |
| Pending edits / sends / notices | **Extend** | `Pending`, `Predict`, `EditWriter`, `TodayViewModel.edit()` (as `EditSink`) | New kinds; notes replaces its own session's pending edit; per-view settling; every edit (notes included) ends the delete Undo offer, as ADR 0041 says |
| Link groups, predict link/unlink | **Port** | `DetailUi.kt` ← `links.ts:31,63,83` | Presentation and prediction only (the core decides) |
| Link candidates | **Reuse** | `SearchLinkCandidates` (unfinished top-level tasks only, cap 20) | The Mac's picker has the same set |
| Quiet "won't notify" note | **Reuse** | `ReminderNotes.noteFor` + `ReminderNoteCard` | Same note in the Reminder section |
| Permission prompt | **Reuse** | `MainActivity.ReminderAccess` | Fires once `next` is non-null and the prompt hasn't been asked |
| Title input | **Extend** | `singleLine`/`MAX_TITLE` (`EntryBar.kt`), now counting code points (`takeCodePoints`) | One title path for the entry bar, detail title, subtask rename and "Add subtask"; fixes UTF-16 `take` cutting surrogate pairs |

## Architecture compliance
| Rule | How |
|---|---|
| Screens read a core view stream, never a Kotlin copy of rules (ADR 0039) | `WatchTask`; Kotlin only predicts its own pending edits and formats |
| Rules live in the core (ADR 0028); no Kotlin mirror computes a stored value (ADR 0042) | Presets and the checklist toggle in `domain` behind the bridge; cycles, limits and refusals in the core; Kotlin bounds only mirror them for input |
| One delete Undo offer, ended by the next edit (ADR 0041) | Unchanged: every detail edit goes through `edit()`, which ends it |
| Latest-value views on `watchView` (ADR 0044) | `WatchTask` uses it; `notifyDay` already marks every view dirty on each commit |
| Generated clients never on the main thread | `DetailModel` flows `flowOn(Dispatchers.Default)`; sends go through `EditWriter` |
| Package rule (`today/` never imports `remind/`, `sync/`, `shell/`) | Everything new is in `today/` and `core/`; the permission prompt stays in `shell/`, triggered by core state |
| Stream errors: `keptStream` resubscribes on every error and hides codes | `WatchTask` has no NOT_FOUND: a missing or deleted task is `deleted` in-band, on the first message too (a resubscribe after sync deleted it shows the notice). `DetailModel` never subscribes to an id with a pending `Add`/`AddSub` until that edit is answered (client-made ids, ADR 0041), so a fresh row never reads as deleted |
| View streams bounded (ADR 0039) | Bounded by one task's fan-out; ADR 0045 amends 0039's cap clause for entity views |
| Writes in tap order, one at a time (ADR 0041) | Via `EditWriter` |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| 1 | TodayScreen, TaskDetail, DetailModel | device (androidTest) |
| 2 | TaskControls in the detail (re-targeted sheet tests) | device |
| 3 | DetailModel.rename, Edit.Rename, takeCodePoints | JVM + device + acceptance (UpdateTask title via WatchTask) |
| 4, 6 | Notes.kt render/toggle/allowedLink, notes.json | JVM (fixture) + device |
| 5 | Notes autosave (debounce, edit_session), Edit.Notes | JVM (DetailModel with a fake clock) + device + acceptance (another client reads notes) |
| 7, 8 | AddSub, Move(parent), Delete+Undo, SetStatus | JVM predict + device + acceptance (AddTask parent, DropTask in parent) |
| 9 | TaskDetail sections by parent | device |
| 10 | WatchTask related/roles, DetailUi groups | Go core + acceptance + device |
| 11, 12 | LinkPicker, SearchLinkCandidates, Edit.Link/Unlink | acceptance + device |
| 13 | DetailModel stack, BackHandler | JVM + device |
| 14 | RepeatEditor, Edit.Repeat | acceptance + device |
| 15, 16 | domain.Presets, bridge.ReminderPresets, ReminderEditor, TimeField | Go unit (fixture) + vitest (fixture) + device |
| 17, 18 | ReminderAccess, remind/ re-arm | device |
| 19, 20 | WatchTask liveness and `deleted`, focused-field rule, Notice.TaskDeleted | acceptance (WatchTask deleted and revived) + JVM + device |
| 21 | edit() failure path | JVM + device |
| 22 | `revealOnToday` clears the stack | device |
| 1, 2, 13 on another day | DetailModel intents from the task view (status, priority, move, delete, subtask edits on a linked task on Thursday) | JVM + device |
| two-view settling | Pending.pendingFor/received with day and task views arriving in both orders | JVM |
| 23, 24 | semantics, reduced motion | device |
| 25 | WatchTask build cost (Go bench), EditTiming | Go bench + @Perf device |
| 26 | everything via the core | acceptance (androidpeer / sync harness) |

## Security considerations
- **New dependency** (commonmark-java, Atlassian/commonmark org, Apache 2.0, no transitive runtime deps).
  Pinned in the version catalog. Its output is only an `AnnotatedString`: no HTML and no WebView.
- Link opening uses an allowlist (http, https, mailto) and an explicit `ACTION_VIEW` intent with
  `FLAG_ACTIVITY_NEW_TASK` and `CATEGORY_BROWSABLE`. Other schemes render as plain text.
- `WatchTask` adds no new trust boundary. It is in-process over the bridge, and on the Mac behind the same
  local handler as every other RPC. It returns only data the snapshot already exposes.
- No titles or notes in logs (a failed edit logs its kind and code).

## Alternatives considered
### GetSnapshot for the task's day + WatchChanges — rejected
ADR 0039 forbids screens from following changes. A snapshot carries the whole carry-over (O(n)) to show one
task, and it has no in-band deletion.
### A unary `GetTask` plus re-reading on every `WatchDay` emission — rejected
It isn't live for related tasks on other days, it doubles the work, and it races with pending edits.
### Kotlin port of `quickChoices` — rejected
It would be a second copy of a time rule that decides a stored instant (ADR 0042 moved `SnoozeAt` into the
bridge for the same reason).
### Rendering notes in Go to HTML in a WebView — rejected
It needs a WebView (XSS surface, slow start, not native text selection), and rendering is presentation.
### A separate detail ViewModel with its own Pending — rejected
Rows and the detail must predict the same edits on the same frame. One `Pending` owned by `TodayViewModel`,
with `DetailModel` as its collaborator, keeps that.

## Risks & open points
- `TodayViewModel` is already 844 lines. `DetailModel` takes the new state and intents to keep it from
  growing further.
- **Notes autosave and `Pending`.** One pending `Notes` edit per session (each save replaces the earlier
  one), so a long typing session doesn't stack hundreds of edits. A view at an older revision must not
  revert the field while the caret is in it (spec: a field being edited keeps the user's text).
- **Undo offer vs notes typing.** Per ADR 0041, any edit ends a delete's Undo offer, so typing notes right
  after deleting a subtask drops the offer (keeping it fails: the core's `UndoAt` refuses once a newer step
  exists). Accepted.
- **Two views, one `Pending`** (ARCH-4): settled per view; tested in both arrival orders.
- **Spec narrowings to confirm at the gate.**
  - Link candidates are unfinished top-level tasks only (the core's and the Mac's rule). Subtasks and done
    tasks can't be picked, but existing links to them still show.
  - The refusal notice is the existing "Couldn't save: <reason>" rather than the spec's literal "Couldn't
    save the change".
- The `WatchTask` view is uncapped (subtasks and links of one task), bounded by one task's fan-out; ADR 0045
  amends ADR 0039's cap clause for it.
- commonmark-java on Android: check that the APK size grows by less than ~250 KB with R8, and that a
  100k-character parse fits AC-25's 300 ms budget on the AVD.

## Proposed ADRs
- `docs/adr/0045-android-task-detail.md` (next free number: the highest on `mobile` and on every branch is
  0044; no in-flight design claims 0045). It covers the task view stream with in-band deletion from the
  first message (amends ADR 0039's list of views and its cap clause: entity views are bounded by one task's
  fan-out), presets and the checklist toggle in the domain behind the bridge (extends ADR 0042's
  precedent), Kotlin notes rendering with a shared fixture, and per-view settling of `Pending` (amends ADR
  0041). ADRs 0039 and 0041 get "amended by 0045" on their status lines. It is written in build
  (BRAIN/decisions is not used in this repo).
