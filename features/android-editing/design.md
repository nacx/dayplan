# Design: Android editing (add, status, priority, delete)
Spec: ./spec.md · Exemplar feature: android-today (`TodayViewModel` collapse overlay, `TodayAcceptanceTest`,
`today/` device tests); core side: device-undo (`undo.go` step plumbing). Visual: option A "Docked bar"
(prototype https://claude.ai/artifact/3WE48rhik4Q7NcSAGNxWTM, `design-options.html`).

## Overview
Every edit is an **intent RPC** the generated client already has (`AddTask`, `StartTask`, `CompleteTask`,
`UncompleteTask`, `SetPhase`, `SetPriority`, `DeleteTask`). The phone predicts each edit in a Kotlin **pending
overlay** (ADR 0014's port, ADR 0039's rule: the overlay holds only pending writes, until a `WatchDay` view at or
past the write's revision confirms them). This feature generalizes android-today's collapse-only overlay into
an ordered list of pending edits, sent by one **serial writer**, so edits reach the core in tap order (AC-18).
The only product rule the phone needs that the API can't give it is **"undo exactly this delete"**. `Undo`
pops the client's newest step, whatever it is. So the core gains one guard: `UndoRequest.step_revision`,
where undo applies only if the client's newest step was committed at that revision, and otherwise fails with
FAILED_PRECONDITION and changes nothing (AC-12, AC-13). Everything else is UI: a docked entry bar, a
clickable status check, a Material `ModalBottomSheet` (option A), and a `SnackbarHost` for the delete Undo and
for failure notices. Sync needs nothing new: the Go loop already pushes local commits 300 ms after they land
(`syncclient/loop.go:199-209`).

## Diagrams

Placement: what changes in each layer (legend: **new** solid accent, **changed** dashed accent, existing grey).
```mermaid
flowchart LR
  classDef new fill:#fde3d7,stroke:#f2541b,stroke-width:2px,color:#18181b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#f4f4f5,stroke:#a1a1aa,color:#3f3f46
  subgraph Android["android/ (platform only, ADR 0028)"]
    Screen["TodayScreen"]:::changed
    Entry["EntryBar"]:::new
    Sheet["TaskSheet"]:::new
    VM["TodayViewModel"]:::changed
    Pend["Pending (edits + apply)"]:::new
    Writer["EditWriter (serial)"]:::new
    Rows["TodayRows.rows()"]:::changed
    Client["PlannerServiceClient (gen)"]:::existing
  end
  subgraph Bridge["mobile/bridge"]
    Call["Core.Call"]:::existing
  end
  subgraph Go["Go core"]
    Conn["connectapi.Server.Undo"]:::changed
    Svc["core.Service.UndoAt"]:::new
    Hist["undo.go step.revision"]:::changed
    Sync["syncclient loop (300 ms kick)"]:::existing
  end
  Proto["planner.proto UndoRequest.step_revision"]:::changed
  Screen --> Entry & Sheet
  Screen --> VM
  VM --> Pend --> Rows
  VM --> Writer --> Client --> Call --> Conn --> Svc --> Hist
  Conn -.-> Proto
  Sync -. "Subscribe (consumer-owned)" .-> Svc
```

Interfaces and implementations: the seams this design adds or changes.
```mermaid
classDiagram
  class Planner {
    <<interface>>
    +Undo(ctx, client) ChangeEvent
    +UndoAt(ctx, client, revision) ChangeEvent
  }
  class Service
  Service ..|> Planner
  class Edit {
    <<sealed>>
    +id String
  }
  Edit <|-- Add
  Edit <|-- SetStatus
  Edit <|-- SetPriorityEdit
  Edit <|-- Delete
  Edit <|-- Restore
  Edit <|-- Collapse
  class Pending {
    +edits StateFlow~List~Edit~~
    +add(edit) Long
    +settle(token, revision)
    +received(viewRevision)
    +drop(token)
  }
  class Predict {
    <<PredictKt>>
    +predict(view, edits) WatchDayResponse
    +predictedNote(from, to, note) String
  }
  class EditWriter {
    +submit(send, onDone)
  }
  class CoreHolder {
    +writer EditWriter
  }
  class TodayViewModel {
    +add(title) Boolean
    +tapCheck(id)
    +setStatus(id, status, note)
    +setPriority(id, priority)
    +delete(id)
    +undoDelete()
    +dismissNotice()
    +onBackground()
    +restoreTitle Flow~String~
  }
  CoreHolder --> EditWriter
  TodayViewModel --> EditWriter
  TodayViewModel --> Pending
  TodayViewModel --> Predict
  Pending --> Edit
  class Transport {
    <<interface>>
  }
  class FakeTransport
  FakeTransport ..|> Transport
  TodayViewModel --> Transport : via PlannerServiceClient
```

Main flow, AC-12: delete, then Undo restores exactly that task.
```mermaid
sequenceDiagram
  actor U as User
  participant S as TaskSheet / Snackbar
  participant VM as TodayViewModel
  participant W as EditWriter
  participant C as Core (bridge → connectapi → Service)
  U->>S: Delete
  S->>VM: delete(id)
  VM->>VM: token = pending.add(Delete(id, snapshot, index)) · undo = DeleteUndo(token, snapshot, index, revision = null) · notice = Deleted(title, n)
  VM->>W: submit(send = DeleteTask, onDone)
  W->>C: DeleteTask(client, id)
  C-->>W: revision r
  W->>VM: onDone(r): pending.settle(token, r) · undo.revision = r
  C-->>VM: WatchDay view (revision ≥ r): task gone, Delete settled
  U->>S: Undo
  S->>VM: undoDelete()
  VM->>VM: pending.add(Restore(snapshot, index)) · notice = null
  VM->>W: submit(send reads undo.revision when it runs: set, the writer is ordered)
  W->>C: Undo(client, step_revision = r)
  alt newest step is the delete
    C-->>W: UndoResponse revision r2
    C-->>VM: WatchDay view ≥ r2: task back, Restore settled
  else step dropped by a synced change (device-undo) or replaced
    C-->>W: FAILED_PRECONDITION
    W->>VM: drop Restore · notice = CantUndo
  end
```

Failure path, AC-19: an edit to a task deleted elsewhere.
```mermaid
sequenceDiagram
  actor U as User
  participant VM as TodayViewModel
  participant W as EditWriter
  participant C as Core
  U->>VM: tapCheck(id) (shown In progress)
  VM->>VM: pending += SetStatus(id, DONE) via CompleteTask
  VM->>W: submit
  W->>C: CompleteTask(client, id)
  C-->>W: NOT_FOUND
  W->>VM: drop edit · notice = Failed("task was deleted elsewhere")
  VM-->>U: row follows the live view (gone), snackbar "Couldn't save: …"
```

Pending edit lifecycle (one entry in `pending`).
```mermaid
stateDiagram-v2
  [*] --> Queued: tap (shown at once)
  Queued --> Sent: writer takes it (in order)
  Sent --> Answered: answer revision r
  Sent --> [*]: ConnectException → dropped + notice
  Answered --> [*]: view.revision ≥ r (confirmed)
  Queued --> [*]: core not Ready → dropped + notice
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `UndoRequest.step_revision` | `api/dayplan/v1/planner.proto` | changed | Optional guard: undo only the step committed at that revision. |
| `connectapi.Server.Undo` | `internal/adapter/connectapi/server.go` | changed | Calls `UndoAt` when `step_revision` is set, else `Undo`. |
| `Planner.UndoAt` / `Service.UndoAt` | `internal/core/core.go`, `planner.go` | new | Guarded undo: FAILED_PRECONDITION (`ErrPrecondition`) unless the newest undo step's `revision` equals the argument. |
| `step.revision` | `internal/core/undo.go` | changed | Commit revision of the step's command, stamped after `announce` in `apply`, and again when Redo puts the step back. A coalesced push takes the newest revision. |
| `today/Pending.kt` | android `today/` | new | `Edit` sealed type and `Pending`, the ordered map with tokens and revisions (`settle`, `received`, `drop`), generalized from the collapse `Override`. |
| `core/EditWriter.kt` | android `core/` (generic, so `CoreHolder` owns it without `core/` importing `today/`) | new | One coroutine (process scope, owned by `CoreHolder`) draining a `Channel` on Dispatchers.Default: sends edits strictly in submit order and reports an answer revision or a `ConnectException` per edit. |
| `today/Predict.kt` | android `today/` | new | `predict(view, edits)` and `predictedNote`: the Kotlin prediction mirror of the core's per-task status/note/reopen rules (ADR 0025), the one place they live on the phone. |
| `CoreHolder` | android `core/` | changed | Owns the process-lifetime `EditWriter`. |
| `TodayViewModel` | android `today/` | changed | Intents (`add`, `tapCheck`, `setStatus`, `setPriority`, `delete`, `undoDelete`, `dismissNotice`, `onBackground`). Holds `pending`, `grace` and `notice`. Combines them with the view into `TodayUiState.Ready`. Collapse moves onto `Pending` (same behaviour). |
| `TodayUiState` / `RowUi` | android `today/` | changed | `Ready` gains `notice: Notice?` and `graceIds`. `RowUi` gains `parentId` and `reopenStatus` (for TalkBack's "Reopen"). New `Notice` sealed type: `Deleted(title, subtasks)`, `CantUndo`, `Failed(reason)`. |
| `TodayRows.rows()` | android `today/` | changed | Takes the applied view (no override map). Keeps grace ids shown while hidden-completed. |
| `today/EntryBar.kt` | android `today/` | new | Option A docked bar: faint +, `BasicTextField` (1,000-char cap, `ImeAction.Done` adds and keeps focus), send arrow shown when non-blank. |
| `today/TaskSheet.kt` | android `today/` | new | Option A `ModalBottomSheet`: title, 7 status rows (`StatusCheck` glyph, name, tick), inline note field under a chosen waiting status or Blocked, `SingleChoiceSegmentedButtonRow` priority (top-level only, as rows show priority only there), red Delete row. Closes when its task leaves the applied view. |
| `TodayScreen` | android `today/` | changed | `Scaffold`-free: adds `EntryBar` at the bottom with `imePadding`, a `SnackbarHost` above it (dark inverse, option A), the clickable `StatusCheck` (48 dp, `onClickLabel`), the row click "Edit task", the sheet host, scroll-to-new-row, and a `LifecycleEventEffect(ON_STOP)` → `onBackground`. |
| `shell/MainActivity` | android `shell/` | changed | Passes the new callbacks (one `TodayActions` object instead of more lambdas). |
| strings | `res/values/strings.xml` | changed | New labels (English, as today). |

## Interfaces & contracts

### Go (core)
```go
// internal/core/core.go, Planner
// UndoAt reverts client's most recent undoable command like Undo, but only when that command was
// committed at revision (the Revision its ChangeEvent returned). When client has no step, or its
// newest step has another revision (a later command, or the step was dropped by a remote change,
// ADR 0013 as amended by 0029), it returns ErrPrecondition and changes nothing.
UndoAt(ctx context.Context, client ClientID, revision uint64) (ChangeEvent, error)
```
```go
// internal/core/undo.go
type step struct {
	// ... existing fields ...
	revision uint64 // commit revision of the step's command (or of its redo); 0 until stamped
}
```
`apply` stamps `h.undo[len(h.undo)-1].revision = ev.Revision` after `announce` (still under `s.mu`). `Redo`
stamps the re-pushed step with the redo's revision. A merged push (`history.merges`) re-stamps the top step.

### Kotlin (android `dev.nacx.dayplan.today`)
```kotlin
/** One pending write, predicted on the view until a view at its answer's revision confirms it. */
sealed interface Edit {
    val id: String                      // the task it targets (Add: the client-made UUID)
    data class Add(override val id: String, val title: String, val day: LocalDate) : Edit
    /** note = the predicted note after the change (predictedNote), what the row shows until confirmed. */
    data class SetStatus(override val id: String, val status: Status, val note: String) : Edit
    data class SetPriority(override val id: String, val priority: Priority) : Edit
    data class Delete(override val id: String, val snapshot: DayTask, val index: Int) : Edit
    data class Restore(override val id: String, val snapshot: DayTask, val index: Int) : Edit
    data class Collapse(override val id: String, val collapsed: Boolean) : Edit
}

// today/Predict.kt: the Kotlin prediction mirror of the core's per-task rules (pure; unit-tested).
/** The view with every pending edit applied, in order. */
fun predict(view: WatchDayResponse, edits: List<Edit>): WatchDayResponse

/**
 * The status note after a change from [from] to [to], mirroring ADR 0025 and domain.Task
 * WithPhase/Complete/Reopen: a change to a different open status clears it (StartTask, SetPhase
 * without a note), the same status keeps it, completing and reopening keep it; an explicit note
 * from the sheet replaces it ([explicit] non-null, "" = none).
 */
fun predictedNote(from: Status, to: Status, note: String, explicit: String? = null): String

/** Pending edits: ordered, each with a token and, once answered, a revision (ADR 0039). */
class Pending {
    val edits: StateFlow<List<Edit>>
    fun add(edit: Edit): Long                     // token
    fun settle(token: Long, revision: Long)       // confirmed now if lastRevision >= revision
    fun received(viewRevision: Long)              // drops every edit with revision <= viewRevision
    fun drop(token: Long)
}

/**
 * Sends edits one at a time, in submit order, off the main thread. Owned by CoreHolder (process
 * lifetime: `CoroutineScope(SupervisorJob() + Dispatchers.Default)`), so edits already submitted
 * are still sent when the view model is cleared (Back on the root activity); a late onDone after
 * the VM is gone only touches the discarded VM's state.
 */
// core/EditWriter.kt (package dev.nacx.dayplan.core)
class EditWriter(scope: CoroutineScope) {
    fun submit(send: suspend () -> Long, onDone: (Result<Long>) -> Unit)
}

/** The VM's record of the latest delete, beside notice; null when no Undo is on offer. */
private data class DeleteUndo(val token: Long, val snapshot: DayTask, val index: Int, var revision: Long?)

sealed interface Notice {
    data class Deleted(val title: String, val subtasks: Int) : Notice
    data object CantUndo : Notice
    data class Failed(val reason: String) : Notice
}
```
`TodayViewModel` public intents: `add(title: String): Boolean` (false when blank: the screen keeps the
text), `tapCheck(id)`, `setStatus(id, status, note: String?)`, `setPriority(id, priority)`, `delete(id)`,
`undoDelete()`, `dismissNotice()`, `onBackground()`, plus the existing `toggleCollapsed` and
`toggleShowCompleted`. One-shot `restoreTitle: Flow<String>` for a failed add.

**Tap → intent (UI mapping, as the desktop's check click):** shown To do / Feedback / Review / Follow-up /
Blocked → `StartTask` (predict DOING); In progress → `CompleteTask` (predict DONE); Done → `UncompleteTask`
(predict `reopen_phase`, or TODO when unset). Notes follow `predictedNote` (StartTask from a waiting status or
Blocked clears the note; Complete and Uncomplete keep it). **Sheet:** To do / In progress → `SetPhase` without a
note (a different status clears the note, the same status keeps it, ADR 0025); Done → `CompleteTask`; a waiting status or Blocked → `SetPhase(phase, note)` (empty field → empty
note). Priority → `SetPriority` (None → UNSPECIFIED). Delete → `DeleteTask`. Add → `AddTask(task_id = UUID,
title, day = local today)`, with no `after_task_id`, so the core appends after the day's own tasks (`newRank`,
`planner.go:1230`). The prediction appends it at the end of the top-level list.

**Undo bookkeeping.** `delete` sets `DeleteUndo(token, snapshot, index, revision = null)`; its `onDone` sets
`revision`. `undoDelete` adds `Restore` and submits a send that reads `revision` when it runs (the writer is
ordered, so the delete has answered by then). If the delete failed, `DeleteUndo` and the notice are cleared, so
no Undo is offered. Any other intent edit, `onBackground`, a newer delete, or the 8 s timeout clears
`DeleteUndo` with the notice.

**Collapse stays a view preference (ADR 0039).** It rides the same `Pending` and writer, but a failed
`Collapse` only logs and drops itself (no notice), and a collapse tap doesn't count as an edit for the delete
snackbar (it doesn't end it).

**Predictions are of the edited task only.** Cascades (completing a parent's subtasks, a series' next
occurrence, blocked flags) and the header counts come from the confirming view a moment later. Kotlin never
re-implements them (ADR 0028).

## API design
The `Undo` RPC comment is rewritten (planner.proto:225-232):
```proto
  // Undo reverts the most recent undoable command of client_id. With nothing to undo it
  // succeeds, changes nothing and returns the unchanged revision, unless step_revision is set:
  // then it undoes only the step that revision names, and fails otherwise.
  // Errors: INVALID_ARGUMENT; FAILED_PRECONDITION when step_revision is set and the client's
  // newest step doesn't have that revision (none, a later command, or dropped because a synced
  // change touched it), when reverting it would create a cycle of BLOCKED_BY links or break the
  // subtask rules (e.g. another client changed the parent since), when the series' open
  // occurrence is no longer a live top-level task, or when it would make a task of a repeating
  // series a subtask (e.g. undoing a stop after another client deleted the open occurrence);
  // ALREADY_EXISTS or NOT_FOUND when the step can no longer be reverted against the current
  // state. A failed undo keeps the step.
```
```proto
// UndoRequest reverts the most recent undoable command of a client.
message UndoRequest {
  // Client whose most recent command is undone.
  string client_id = 1 [(buf.validate.field).string = {
    min_len: 1
    max_len: 64
  }];
  // Revision of the step to undo: the revision returned by the command that recorded it, by the
  // latest command merged into that step (e.g. a run of SetPriority on one task), or by the Redo
  // that restored it. When set, only that step is undone: if the client's most recent step has
  // another revision (a later command, or the step was dropped because a synced change touched
  // the same task), nothing changes and the call fails with FAILED_PRECONDITION. Unset: undo the
  // most recent step, whatever it is. Lets a client offer "undo this" (e.g. a snackbar after a
  // delete) without reverting anything else.
  optional uint64 step_revision = 2 [(buf.validate.field).uint64.gt = 0];
}
```
| RPC | HTTP | Errors | Permission |
|---|---|---|---|
| `Undo` (with `step_revision`) | `POST /v1/history:undo` (unchanged binding, body `*`) | INVALID_ARGUMENT (validation); FAILED_PRECONDITION (no matching step, or the step no longer fits, as today); ALREADY_EXISTS / NOT_FOUND (the step can't be reverted against the current state, as today) | same as every planner RPC (local API, no auth) |

**Phone handling:** any failure of the targeted undo shows `Notice.CantUndo` ("Can't undo: changed on another device"): every cause means another write got in the way, and the user's only remedy is the same. The code is logged.

Compatibility: a new optional field. Checked on a scratch copy of `api/` with the field applied
(`go tool -modfile=tools/go.mod buf`): `buf format -d --exit-code` clean, `buf lint` clean, `buf breaking
--against '.git#ref=origin/mobile,subdir=api'` clean. Old clients don't
send it and get today's behaviour. `Redo` gets no guard (the phone has no redo, YAGNI). Regenerate Go, TS
(`ui/src/gen`, unused there) and Kotlin (`android/app/gen`).

## Data model & migrations
None. `step.revision` is in memory, like the undo history itself (ADR 0005).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Pending overlay, confirm by revision | **Extend** | `TodayViewModel` `Override`/`settle`/`received`/`drop` (:56-164) → `today/Pending.kt` | Same rule (ADR 0039), generalized from one boolean to ordered edits. Collapse moves onto it, so there's one overlay, not two. |
| Serial send queue | **New** (mirrors) | `core/EditWriter.kt` | The web's `TaskStore` serial queue (`tasks.svelte.ts`) is TS. Kotlin has none (each collapse tap launched its own coroutine). |
| Completion grace | **New** (port of behaviour) | `TodayViewModel.grace` (ids + 2 s jobs) | `ui/src/lib/grace.svelte.ts` is the desktop's (600 ms). The phone's duration is settled at 2 s. A small VM-local set needs no class. |
| Status glyph | **Reuse** | `StatusCheck` (`TodayScreen.kt:327`) | Made internal and reused in the sheet's rows and the clickable check. |
| Priority dot | **Reuse** | `PriorityDot` (`TodayScreen.kt:359`) | Used in the segmented buttons. |
| Stream keeping | **Reuse** | `keptStream` (`core/Streams.kt`) | Unchanged. |
| Text field | **Reuse pattern** | `BasicTextField` as in `sync/PasteLink.kt:66` | Same styling approach, no Material `TextField` chrome (Desk list look). |
| Sheet / snackbar | **New** (library) | M3 `ModalBottomSheet`, `SnackbarHost`, `SingleChoiceSegmentedButtonRow` | None used yet. Option A is the stock components. |
| Undo of one specific command | **Extend** | `Service.UndoAt` beside `Undo` (`planner.go:821`), `step.revision` | `Undo` can't target a step. `UndoAt` shares Undo's body (one private `undo(client, guard)`). |
| Sync push after writes | **Reuse** | syncclient loop debounce (`loop.go:199-209`) | Already pushes local commits. Nothing to wire. |
| Slow-core tests | **Reuse** | `FakeTransport` + latch (`TodayAcceptanceTest.kt:134-145`) | The held-answer pattern for AC-17/18/19. |
| Device test helpers | **Extend** | `TodaySupport.kt` (`row`, `facts`, `waitForRow`), `TestSupport.kt` (`add`, `setPhase`) | Add `tapCheck`, `openSheet`, `typeTask`. |
| Peer for AC-20 | **Reuse** | `test/androidpeer` `/tasks` + `Peer.kt` | Reads the hub's tasks after the phone's edits. |

No **Extract**: the collapse overlay is moved and generalized, not duplicated.

## Architecture compliance
| Rule (architecture.md / ADRs) | How this design honors it |
|---|---|
| Android is platform only, no product rule in Kotlin (0028) | Cascades, ordering, counts and undo rules stay in the core. Kotlin predicts only the edited field, and the view wins. The tap→intent mapping is UI, as on desktop. |
| Overlay holds only pending writes, confirmed by view revision; intent writes keep the notice (0039, 0014) | `Pending` + `received(view.revision)`. Failures show `Notice.Failed`. |
| Client-made IDs (0014) | `AddTask.task_id` = UUID, so the pending row's key equals the confirmed row's (no flicker). |
| Generated clients never on the main thread | `EditWriter` runs on Default. StrictMode `penaltyDeath` in debug. AC-23 checks the calling thread with a recording client decorator. |
| Intent RPCs, not field updates (0011) | Only intent RPCs are used. |
| Undo per client, steps dropped by remote changes (0005, 0013, device-undo) | `UndoAt` respects drops: a dropped step can't match the revision. |
| API evolution: additive, protovalidate, buf breaking clean | One optional field with a `gt: 0` rule. |
| Composition | No new wiring: the VM is still built in `MainActivity` with `CoreHolder`. |
| Tenets: no modal dialogs, never wait, in place | A bottom sheet (dismissible, no confirmation dialog), optimistic edits, no spinner. Option A was the user's pick. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 add | EntryBar, VM.add, predict(Add), AddTask | JVM acceptance (VM + FakeTransport), device (`EditingTest`) |
| AC-2 blank | EntryBar, VM.add returns false | JVM unit, device |
| AC-3 1,000 cap | EntryBar | device |
| AC-4 repeated adds order | EditWriter order, AddTask append | JVM acceptance (held answers), device |
| AC-5 check cycle | VM.tapCheck mapping, Start/Complete/Uncomplete | JVM acceptance, device |
| AC-6 parent cascade | core view | device |
| AC-7 grace | VM.grace, rows() | JVM acceptance (virtual time), device |
| AC-8 sheet opens/closes | TaskSheet, row click | device |
| AC-9 status from sheet | TaskSheet, SetPhase/CompleteTask | JVM acceptance, device |
| AC-10 note | TaskSheet note field, SetPhase(note) | JVM acceptance, device |
| AC-11 priority | TaskSheet segmented, SetPriority | JVM acceptance, device |
| AC-12 delete + Undo exact | VM.delete/undoDelete, Restore, `UndoAt` | Go acceptance (`test/acceptance/android-editing`, step_revision), JVM acceptance, device |
| AC-13 undo after remote change | `UndoAt` + device-undo drop, Notice.CantUndo | Go acceptance (Replica `ApplyRemote`), JVM acceptance (FAILED_PRECONDITION → notice) |
| AC-14 snackbar ends | VM notice lifecycle, Snackbar 8 s, ON_STOP | JVM acceptance (virtual time), device |
| AC-15 no snackbar otherwise | VM | JVM acceptance |
| AC-16 sheet follows view | TaskSheet reads applied view | device (OTHER client edits) |
| AC-17 optimistic, no flicker | Pending, received | JVM acceptance (held answer, stale view) |
| AC-18 quick taps in order | EditWriter, tap from applied view | JVM acceptance |
| AC-19 failure reverts | Pending.drop, Notice.Failed, restoreTitle | JVM acceptance (NOT_FOUND), device |
| AC-20 sync to Mac | existing loop | device `sync/` test with `make android-peer` |
| AC-21 TalkBack | semantics on check, row, sheet, entry, snackbar | device (`EditingA11yTest`) |
| AC-22 perf | predict + rows on the hot path | `@Perf` device (`EditingPerfTest`), android-today perf suite |
| AC-23 no main-thread calls | EditWriter on Default | JVM: a recording `PlannerServiceClientInterface` decorator asserts the calling thread is never the named single-thread `setMain` dispatcher (`FakeTransport.threads` always reads `dayplan-core`, so it can't prove this); StrictMode `penaltyDeath` in device runs |
| Core guard | `step.revision`, `UndoAt` | Go unit (`undo_test.go`, `planner_test.go`) |

## Security considerations
No new trust boundary. `step_revision` is a number validated `> 0`. A mismatch reveals only "not your newest
step" to the same client. Titles go through the core's existing validation (1..1000, protovalidate). Nothing
new is logged beyond error codes (as today).

## Alternatives considered
### Kotlin-only undo with a dedicated delete client ID — rejected
Deletes sent as `android-delete` (only deletes on that stack). After a sync drop, Undo would revert the
*previous* delete, breaking AC-13. A fresh client per delete would churn the 64-client LRU and could evict the
Mac's own undo history.
### Undo with no guard, check the answer afterwards — rejected
Undo would already have reverted the wrong step. "Fixing" it with Redo is racy and can itself be dropped.
### Return "nothing changed" (unchanged revision) on a mismatch instead of FAILED_PRECONDITION — rejected
The client can't tell "not applied" from "applied, but the view revision moved anyway". An explicit
precondition error is what conditional requests use, and it maps one-to-one to the "Can't undo" notice.
### Predict counts and cascades in Kotlin — rejected
That duplicates core rules (ADR 0028). The confirming view arrives within milliseconds on the device. The
spec's ACs ask for the edited row at once, and the counts follow the view.
### Keep one coroutine per tap (as collapse does today) — rejected
Taps could reach the core out of order (AC-18 fails, AC-4's add order is racy).

## Risks & open points
- **Add's predicted position.** The prediction appends to the end of the top-level list. When today also shows
  tasks *completed today but planned for a later day* (they sort last), the confirmed row lands just before
  them, so it moves once. That's rare, and the move is the view's correction, not a flicker of the edited value.
- **Counts lag** pending edits until the view confirms them (milliseconds on device, seconds only with the
  held-answer test core). Accepted (above).
- **Snackbar accessibility timeout:** use `AccessibilityManager.getRecommendedTimeoutMillis(8000,
  FLAG_CONTENT_TEXT or FLAG_CONTENT_CONTROLS)`, which returns "until dismissed" behaviour when the user's a11y
  timeout is set, plus `SnackbarDuration.Indefinite` while TalkBack is on (AC-21).
- **"Added <title>" announcement:** `announceForAccessibility` is deprecated on API 36+. Use a polite live region
  on a visually-hidden status text that the VM updates.
- **`ModalBottomSheet` and the IME:** the note field opens the keyboard inside the sheet. Use the sheet's
  `contentWindowInsets` with IME so the field stays visible. Check on the AVD and the Nord 4 (Android 16).

## Proposed ADRs
- **`docs/adr/0041-android-editing-and-targeted-undo.md`** (claimed: highest on `origin/mobile` is 0040, and
  no in-flight design claims 0041). It covers (1) `UndoRequest.step_revision` / `Planner.UndoAt`: undo
  only a named command, with FAILED_PRECONDITION otherwise. This amends [0013](0013-undo-steps.md), and 0005
  gets an "amended by" note. (2) Android edits: one ordered pending-edit overlay with a serial writer, and
  predictions of the edited field only, refining [0039](0039-android-day-views-and-zone.md) (0039's status
  line gains "refined by 0041"). Written to `docs/adr/` during build (this repo doesn't use `BRAIN/decisions/`).
