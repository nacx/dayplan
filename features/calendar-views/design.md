# Design: Week and month views with drag and drop between days
Spec: ./spec.md · Exemplar feature: drag-reorder (c7a42d4, `.factory/features/drag-reorder/design.md`)

## Overview
The feature is almost entirely UI. The views are projections of the one `TaskStore` (architecture.md: "views are projections of one store"). The single-day list (`TaskList.svelte`) holds per-view state today: the grace set, the `/` filter, selection, the new-task line and the row actions. The week and month grids need all of it, and spec AC-26/AC-27 require that the grace set and the filter survive a view switch. So the shared state moves out of `TaskList` into four small modules:
- `Grace` and `Filter` in `ui/src/lib`,
- `rowActions` in `ui/src/lib/actions.ts`,
- the extracted `CommandBar` and `NewTaskLine` components.

`TaskList` is migrated onto them, and a new `CalendarGrid` (week or month) with `DayCell`s uses the same pieces. `App.svelte` owns a `ViewState`: the view mode (remembered), the focused day, the shared selected task ID, and period stepping. It mounts exactly one view at a time, so only one view registers row keys and drag monitors.

Drag between days extends `dnd.ts` with the day-cell target it already reserves (ADR 0007), `order.ts` with an append rule (ADR 0017), and `flip.ts` with a cross-cell trigger. `TaskStore` gains a per-day index, so a 42-cell month doesn't scan every task 42 times (AC-6), and a `coverRange`, so the visible period plus one period each side is loaded ahead of time (ADR 0011).

The core has one fix: `MoveTask` to another day carries the task's subtasks in the same step (AC-24; the proto already promises "subtasks always carry their parent's day"). Nothing in the API shape changes.

## Visual design (chosen at the design gate)
Proposals canvas: https://claude.ai/artifact/2ajpQEW7gVK5WgnxB7S6UW (artboards Month C, Week B, Selector C).
- **Month: "soft cards" with A's row markers.** Day cells are rounded cards (`--radius-row`, `--surface`, a hairline shadow) on `--bg` with a 6 px gap. A narrow left column shows ISO week numbers (`W49`). Columns are `30px repeat(5, 1fr) repeat(2, .7fr)`: weekends are narrower and use a quieter surface. Days outside the month are outlined cards with no fill and muted text. Today's card has a 1.5 px accent outline, an accent day number and a small uppercase "Today" label. The header period title is 22 px/600 "December" plus a muted "2026". Compact rows use the **round check glyph** (done and in-progress states) and the **coloured priority dot**, as in the list. `MONTH_CAP = 4`, then "+N more".
- **Week: "focus column".** The focused day's column is wide (flex 3.2 against 1), sits on a raised `--surface` card with `--bar-shadow`, and renders **full `TaskRow`s** (not compact): the In progress tag, the carried and notes glyphs, and its `NewTaskLine`. The other six columns render `compact` rows and show the open count in their header button. Shift+←/→, or a click on a day's header button, moves the focus. Column widths animate with `flex-grow` at `--motion` (160 ms) and snap under reduced motion. This is a layout transition the user triggers, an explicit exception to "transform/opacity only" that design.md records. Week columns are never capped.
- **View selector: glyph toggles.** `ViewTabs` is a `role="tablist"` "View" of three 26×24 icon buttons (list, week and month glyphs, inline stroke SVG at `--glyph-stroke`), placed at the right of the header before "Show completed". The current one is `--surface-selected` with `--accent`, the others are muted with a `--surface-hover` hover. Accessible names are "List view", "Week view" and "Month view". Tooltips add the key: "List view (L)".

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, **existing** = grey.
```mermaid
flowchart LR
  subgraph UI["ui/ (Svelte)"]
    App["App.svelte"]:::changed
    VS["ViewState (view.svelte.ts)"]:::new
    Tabs["ViewTabs.svelte"]:::new
    TL["TaskList.svelte"]:::changed
    CG["CalendarGrid.svelte"]:::new
    DC["DayCell.svelte"]:::new
    Shared["Grace · Filter · rowActions<br/>CommandBar · NewTaskLine"]:::new
    Row["TaskRow.svelte"]:::changed
    Lib["dnd.ts · order.ts · flip.ts · day.ts · prefs.ts"]:::changed
    Store["TaskStore (tasks.svelte.ts)"]:::changed
    Client["api/client.ts"]:::existing
  end
  subgraph Adapter["internal/adapter/connectapi"]
    H["Server.MoveTask"]:::existing
  end
  subgraph Core["internal/core"]
    P["Service.MoveTask"]:::changed
    Apply["Service.apply / undo step"]:::existing
  end
  App --> VS
  App --> Tabs
  App --> TL
  App --> CG
  App --> Shared
  App --> Store
  TL --> Store
  CG --> Store
  CG --> DC --> Row
  TL --> Row
  TL --> Shared
  CG --> Shared
  CG --> Lib
  TL --> Lib
  Shared --> Store
  Store --> Client --> H --> P --> Apply
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:5 3
  classDef existing fill:#eee,stroke:#999,color:#333
```

UI types and their users. The names match "Interfaces & contracts".
```mermaid
classDiagram
  class ViewState {
    +mode: ViewMode
    +offset: number
    +selectedId: string|null
    +focused: Date
    +period: Period
    +switchTo(mode)
    +step(dir)
    +focusDay(day)
    +home()
  }
  class Grace {
    +leaving: ReadonlySet~string~
    +start(id, onhide)
    +cancel(id)
    +dispose()
  }
  class Filter {
    +draft: string
    +filtering: boolean
    +query: string
    +matches(task) bool
    +open()
    +clear()
  }
  class RowActions {
    +toggleDone(task)
    +toggleDoing(task)
    +cycle(task)
    +cyclePriority(task, dir)
    +remove(task)
    +commit(task, title)
    +saveNotes(task, text, session)
  }
  class TaskStore {
    +dayOrder(day, today)
    +forDay(day, keep, today)
    +dayTasks(day)
    +coverRange(from, to)
    +move(id, target, session)
    +add(title, day, after)
  }
  class CalendarGrid
  class TaskList
  App --> ViewState
  App --> Grace
  App --> Filter
  TaskList --> RowActions
  CalendarGrid --> RowActions
  RowActions --> TaskStore
  RowActions --> Grace
  TaskList --> Filter
  CalendarGrid --> Filter
  CalendarGrid --> ViewState
  TaskList --> ViewState
  App --> TaskStore
  TaskList --> TaskStore
  CalendarGrid --> TaskStore
```

AC-17 happy path and AC-25 failure path: a drag from Monday's cell to a spot between A and B on Wednesday.
```mermaid
sequenceDiagram
  actor U as User
  participant DC as DayCell (Wed)
  participant CG as CalendarGrid (monitorTasks)
  participant O as order.ts planMove
  participant S as TaskStore
  participant F as flip
  participant API as MoveTask RPC
  participant C as core Service.MoveTask
  U->>DC: drag C over A's bottom edge
  DC-->>CG: onHover {row A, bottom} → dropAt (indicator)
  U->>DC: release
  CG->>O: planCellDrop(C, {above:A, below:B}, Wed, dayOrder(Wed), dayTasks)
  O-->>CG: MoveTarget {day: Wed, after: A, before: B, rank}
  CG->>F: before()
  CG->>S: move(C, target)
  S-->>CG: optimistic render (C in Wed's cell)
  CG->>F: play() (cross-cell slide)
  S->>API: MoveTask{day Wed, after A, before B}
  API->>C: MoveTask (moves C and its subtasks in one step)
  alt accepted
    C-->>S: Result + ChangeEvent → pending op retired
  else FAILED_PRECONDITION (stale neighbours)
    C-->>S: error
    S-->>CG: rollback (C back on Mon) + notice "Couldn't save…"
  end
```

AC-1 and AC-3: a view switch.
```mermaid
sequenceDiagram
  actor U as User
  participant A as App (keydown)
  participant V as ViewState
  participant S as TaskStore
  U->>A: w
  A->>V: switchTo("week")
  V->>V: savePrefString(view) · period = week(focused)
  A->>S: coverRange(period.from − 7, period.to + 7)
  A-->>U: {#if} mounts CalendarGrid(week), reading S.forDay per cell from the index
  Note over A,U: selectedId is kept when the task is visible in a cell of the period
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `ViewState` | `ui/src/lib/view.svelte.ts` | new | `mode` ("list" \| "week" \| "month", persisted), `offset` (the focused day in days from today, so it survives rollover like today's `offset`), `selectedId` shared across views, the derived `focused`/`period`, `step(±1)` by period (month clamps), `focusDay`, `home` |
| `Grace` | `ui/src/lib/grace.svelte.ts` | new (extract) | The `leaving` set plus timers (`--grace`), moved out of `TaskList.svelte:72-74,193-211,237-247`. One instance owned by `App` |
| `Filter` | `ui/src/lib/filter.svelte.ts` | new (extract) | `draft`, `filtering`, `query`, `matches(task)`, moved out of `TaskList.svelte:76-95`. One instance owned by `App` |
| `rowActions` | `ui/src/lib/actions.ts` | new (extract) | Row intents shared by the list and the cells (`TaskList.svelte:150-234,336-350`): status, done, doing, priority, delete, commit title, notes |
| `CommandBar` | `ui/src/lib/components/CommandBar.svelte` | new (extract) | The add/filter bar (`TaskList.svelte:371-391,511-554`), bound to `Filter`. `onsubmit(title)` adds to the view's day |
| `NewTaskLine` | `ui/src/lib/components/NewTaskLine.svelte` | new (extract) | The in-place new-task line (`TaskList.svelte:395-423,579-598`). The list uses it below a row, a cell at its end |
| `ViewTabs` | `ui/src/lib/components/ViewTabs.svelte` | new | `role="tablist"` "View": three glyph toggle tabs named "List view" / "Week view" / "Month view" (`aria-selected`, tooltip with the key); current = `--surface-selected` + accent |
| `CalendarGrid` | `ui/src/lib/components/CalendarGrid.svelte` | new | Week (7 columns, the focused one wide with full rows) or month (week-number column + 4–6 rows of card cells, narrower weekends) of `DayCell`s. It owns the grid's selection (selected day, row), key table, the one `monitorTasks`, one `createFlip` over the grid, the expanded month week, and the cell new-task line. It renders `CommandBar`, the `header` snippet and its own hint footer |
| `DayCell` | `ui/src/lib/components/DayCell.svelte` | new | One day: a heading button (weekday + date, or the day number), `<ul role="listbox" aria-label="<long date>">` of `TaskRow`s, the month cap plus "+N more", an empty-area `dayDropTarget`, and an optional `NewTaskLine` |
| `TaskList` | `ui/src/lib/components/TaskList.svelte` | changed | Migrated onto `Grace`, `Filter`, `rowActions`, `CommandBar`, `NewTaskLine` and `ViewState.selectedId`. It no longer clears the selection on a view switch, only when `offset` changes within the list. Its behaviour doesn't change |
| `TaskRow` | `ui/src/lib/components/TaskRow.svelte` | changed | New props `compact` (cell layout: single-line title with ellipsis, hidden affordances `display:none` while not selected), `slot` (the cell's dayKey) and `echo` (a twin rendering, see Twin renderings: ids suffixed with `slot`, `data-echo` instead of `data-id`, still draggable). Drag data gains `day`, `from` and `done`, and the drop target gains `day` |
| `App.svelte` | `ui/src` | changed | Owns `ViewState`, `Grace` and `Filter`, the header (adds `ViewTabs`, a period label, ‹ › named "Previous/Next day\|week\|month"), the global keys `w`/`m`/`L` plus period-aware ←/→ and `t`, `main.wide` in grid modes, `coverRange` effect, `{#if}` one view |
| `TaskStore` | `ui/src/lib/stores/tasks.svelte.ts` | changed | A per-day index (`#index`, rebuilt once per `#render`) behind `dayOrder`/`forDay`/`dayTasks`. `coverRange(from, to)`. The `move` prediction carries subtasks |
| `dnd.ts` | `ui/src/lib` | changed | `DragData` gains `day`, `done`. `DropTarget \| {type:"day"; day}`. `dayDropTarget`. `resolve` prefers the innermost row, then the day. `canDrop` refuses a done task on another day |
| `order.ts` | `ui/src/lib` | changed | `planCellDrop` (row drop in a cell, always on the cell's day) and `planAppend(id, day, dayTasks)` (end-of-day landing) |
| `flip.ts` | `ui/src/lib` | changed | `relocated(prev, next)`: a kept row changed slot (day) or order |
| `day.ts` | `ui/src/lib` | changed | `startOfWeek`, `addMonths` (clamped), `weekDays`, `monthGrid`, `longDay`, `weekLabel`, `monthLabel` |
| `prefs.ts` | `ui/src/lib` | changed | `loadPrefChoice` / `savePrefChoice` for a string from an allowed set |
| `Service.MoveTask` / `history.push` | `internal/core/planner.go:332`, `undo.go:94` | changed | On a day change, every descendant gets the new day in the same step; same-session merges union the after maps |
| proto doc | `api/dayplan/v1/planner.proto:122` | changed (doc only) | One sentence: a move to another day moves the task's subtasks with it |
| tokens / design.md | `ui/src/styles/tokens.css`, `docs/design.md` | changed | `--card-shadow`, `--surface-weekend` (light/dark), `--grid-gap`. design.md documents the month cards, the week focus column (the flex-grow exception), the glyph selector and the view keys |
| ADR | `docs/adr/0019-calendar-views.md` (number checked at write time) | new | See Proposed ADRs |

## Interfaces & contracts

```ts
// ui/src/lib/view.svelte.ts
export type ViewMode = "list" | "week" | "month";
export const VIEW_PREF = "dayplan.view";
export interface Period { mode: ViewMode; from: Date; to: Date; days: Date[]; label: string }
export class ViewState {
  constructor(today: Today);            // mode from loadPrefChoice(VIEW_PREF, "list", MODES)
  mode: ViewMode;                       // $state
  offset: number;                       // $state: focused day = addDays(today.date, offset)
  selectedId: string | null;            // $state, shared by every view
  readonly focused: Date;               // $derived
  readonly period: Period;              // $derived: list = [focused]; week = weekDays(focused);
                                        //           month = monthGrid(focused) (4–6 full weeks)
  switchTo(mode: ViewMode): void;       // keeps offset and selectedId; saves the pref
  step(dir: -1 | 1): void;              // list ±1 day; week ±7; month addMonths(focused, dir) (clamped)
  focusDay(day: Date): void;            // sets offset (Shift+arrows, cell click)
  home(): void;                         // offset = 0
}

// ui/src/lib/grace.svelte.ts
export class Grace {
  readonly leaving: ReadonlySet<string>;                // SvelteSet; passed as forDay's keep
  start(id: string, onhide?: (id: string) => void): void; // hides after cssMs("--grace", 600)
  cancel(id: string): void;
  dispose(): void;                                      // clears timers (App onDestroy)
}

// ui/src/lib/filter.svelte.ts
export class Filter {
  draft: string; filtering: boolean;                    // $state
  readonly query: string;                               // $derived: trimmed lower-case when filtering
  matches(t: Task): boolean;                            // title or notes contain query; true if none
  open(): void; clear(): void;                          // "/" and Esc / Backspace-on-empty
}

// ui/src/lib/actions.ts
export interface RowActions {
  toggleDone(t: Task): void; toggleDoing(t: Task): void; cycle(t: Task): void;
  cyclePriority(t: Task, dir: 1 | -1): void; remove(t: Task): void;
  commit(t: Task, title: string): void; saveNotes(t: Task, text: string, session: string): void;
}
/** onhide runs when a completed row's grace ends, so the view can move its selection. */
export function rowActions(store: TaskStore, grace: Grace, onhide: (id: string) => void): RowActions;

// ui/src/lib/day.ts (additions)
export function startOfWeek(d: Date): Date;                // the Monday on or before d
export function addMonths(d: Date, n: number): Date;       // same day of month, clamped to the last
export function weekDays(d: Date): Date[];                 // Mon..Sun of d's week
export function monthGrid(d: Date): Date[];                // Monday before the 1st .. Sunday after the last, 28–42 days
export function longDay(d: Date): string;                  // "Tuesday, December 1" (cell listbox label)
export function weekLabel(d: Date): string;                // "Nov 30 – Dec 6, 2026"
export function monthLabel(d: Date): string;               // "December 2026"
// periodLabel(mode, d) lives in view.svelte.ts (day.ts stays free of view types)

// ui/src/lib/prefs.ts (additions)
export function loadPrefChoice<T extends string>(key: string, fallback: T, allowed: readonly T[]): T;
export function savePrefChoice(key: string, value: string): void;

// ui/src/lib/dnd.ts (changed)
/** day = the task's own day (dayKey); from = the day of the cell (or list) the drag started in. */
export type DragData = { type: "task"; id: string; day: string; from: string; done: boolean };
export type DropData = { type: "row"; id: string; day: string } | { type: "day"; day: string };
export type DropTarget =
  | { type: "row"; id: string; day: string; edge: "top" | "bottom" }
  | { type: "day"; day: string };
export function draggableTask(o: { id: string; day: () => string; from: () => string; done: () => boolean;
  canDrag: () => boolean; ondrag?: (dragging: boolean) => void }): Attachment<HTMLElement>;
export function taskDropTarget(o: { id: string; day: () => string }): Attachment<HTMLElement>;
// canDrop: not its own rendering, and (!source.done || target cell day === source.day):
// a completed task only reorders within the cell of its own day (AC-22); from a completion-day
// cell on another day it can't be dropped anywhere (no indicator)
export function dayDropTarget(o: { day: () => string }): Attachment<HTMLElement>;
// same canDrop rule; resolve(): innermost row target if any, else the day target
export function monitorTasks(o: { onHover(t: DropTarget | null): void;
  onDrop(source: DragData, t: DropTarget | null): void }): () => void;
// null = cancelled or no valid target: a no-op. Hover dedupe compares type+id+day+edge

// ui/src/lib/order.ts (additions; planMove unchanged and still used by the list)
/** The landing rule for a row drop in a grid cell (ADR 0017 + 0019). cellOrder is the cell's
 *  dayOrder (hidden rows included). If the source's own day is the cell's day, it is exactly
 *  planMove(cellOrder, id, drop, cellDay, dayTasks). Otherwise the task always lands on cellDay:
 *  when the drop point is between two rows of cellDay's own section, between those; when it is
 *  in another group of the cell (today's carried block, a past cell's completed-on-this-day
 *  block), at the nearest end of cellDay's own section (first if the group sorts before it, last
 *  if after); an empty own section gives both neighbours empty. Neighbours and rank come from
 *  dayTasks(cellDay). null only when the result is the task's current place. Table-tested over
 *  every group shape: carried block, completed-elsewhere block, own section, empty own section,
 *  and drops at each boundary. */
export function planCellDrop(source: Task, drop: Drop, cellDay: PbDate,
  cellOrder: readonly Task[], dayTasks: DayTasks): MoveTarget | null;
/** End-of-day landing for a drop on a cell's empty area, "+N more", or below a capped cell's
 *  last shown row: after the last task of dayTasks(day) (excluding id). null when the task is
 *  already last on that day (a no-op). An empty day gives {after: undefined, before: undefined}. */
export function planAppend(id: string, day: PbDate, dayTasks: DayTasks): MoveTarget | null;

// ui/src/lib/flip.ts (addition; reordered kept for the list)
/** prev/next: "<dayKey>|<id>" in grid order. True when a kept id changed day, or kept ids changed order. */
export function relocated(prev: readonly string[], next: readonly string[]): boolean;

// ui/src/lib/stores/tasks.svelte.ts (changed)
class TaskStore {
  dayOrder(day: Date, today?: Date): Task[];   // same semantics; reads #index (by day, by completion day,
  forDay(day: Date, keep?: ReadonlySet<string>, today?: Date): Task[]; //   unfinished-before-today list)
  dayTasks(day: PbDate): Task[];               // index lookup
  coverRange(from: Date, to: Date): void;      // like cover(day) but for an explicit span; queues only the missing slices
  cover(day: Date): void;                      // = coverRange(day − 42, day + 42) (unchanged behaviour)
}
// #index is a plain field, rebuilt lazily on first read after #render replaces `tasks`
// (keyed on the Map's identity): one pass, groups sorted with compareTasks. It holds
// byDay (top-level by own day), byCompletion (done, by completion day) and unfinished (all
// unfinished top-level, sorted). Nothing in it depends on today: dayOrder cuts the carried
// block (unfinished with day < today) at read time, so a midnight rollover stays correct.
// The "move" prediction also sets day on every descendant when the day changes.
```

Component props:
```ts
// TaskRow (additions): compact?: boolean = false; slot?: string (cell dayKey; the list passes its day); echo?: boolean = false
// DayCell
{ day: Date; today: Date; rows: Task[] /* forDay ∩ filter */; cap: number | null; wide: boolean /* full TaskRows (week focus column) */; dimmed: boolean
  /* outside the month */; selectedId: string | null; editingId; expandedId; dropAt: DropTarget | null;
  adding: boolean; actions: RowActions; query: string; onselectday(); onselect(id); onedit(id);
  onexpandweek(); onadd(title); onaddclose(); ... }   // row callbacks mirror TaskList → TaskRow
// CalendarGrid
{ store: TaskStore; view: ViewState; grace: Grace; filter: Filter; today: Date; header: Snippet }
// TaskList (changed): + view: ViewState; grace: Grace; filter: Filter (offset/day come from view)
```

Go (core), `internal/core/planner.go`:
```go
// MoveTask (changed): when day != old.Day, the step also moves every descendant of old
// (ParentID chain) to day, keeping each one's rank: one step, one event, undone together.
func (s *Service) descendants(id domain.ID) []domain.Task // live tasks whose ParentID chain reaches id, any day
```
`step` already has multi-task `before`/`after` maps (`undo.go:43-48`), so the cascade needs no new undo kind. Coalescing must change with it: `history.push` merges a same-session move by overwriting `after` (`undo.go:94`), so a run whose first step crossed days (P and its subtasks) followed by a same-day step (P only) would redo without the subtasks. The merge becomes a **union, newer wins** (`maps.Copy(top.after, s.after)`; `before` keeps the oldest). This is an ADR 0013 amendment recorded in ADR 0019.

UI mirrors, changed in the same slice with cross-checked tests (conventions: prediction mirrors):
- the `move` prediction sets `day` on every descendant when the day changes;
- `Step`/`UndoMirror.record` become multi-task (before/after maps keyed by id) and merge with the same union rule, so a predicted undo/redo restores the subtasks too;
- the move op's confirmation keeps the predicted descendants until the change event arrives (the response carries only the parent), so subtasks don't snap back between the answer and the event.
Tests: Go `TestMoveTaskCarriesSubtasks` (move, undo, redo), `TestUndoMoveSessionCascadeMerge` (crossing step + same-day step in one session, then undo/redo); TS `UndoMirror` and `tasks.test.ts` twins of both.

### Behaviour rules the components implement
- **Cell rows**: `rows = store.forDay(day, grace.leaving, today).filter(filter.matches)`. The carried flag is `!isDone(t) && dayKey(t.day) < dayKey(day)` (true only in today's cell).
- **Twin renderings.** A task can render in two cells: an unfinished task carried over (its own day and today), and a task completed on a later day than its own (its own day and the completion day, ADR 0015; with show-completed on or during grace). The **canonical** rendering is the one in the cell of the task's own day. If that cell isn't in the period, the canonical rendering is the first rendering in grid order. Every other rendering gets `echo`:
  - its DOM ids are suffixed with the cell's day (`task-{id}-{dayKey}`, `title-{id}-{dayKey}`), so ids and `aria-labelledby` stay unique;
  - it carries `data-echo` instead of `data-id`, so FLIP measures only the canonical rendering;
  - it stays draggable and a drop target. `DragData.from` is the echo's cell, so `planCellDrop` treats a drop in today's cell as a drop on today (spec: a carried task dragged from today's cell or from its own cell);
  - selection: the selected rendering is the one in the focused day's cell, so twins are never both selected.
- **Selection**: the grid selects (`view.focused`, `view.selectedId`). The selected row is the one in the focused day's cell, so an `echo` row and its today twin are never both selected. Selecting a day selects its first row, or `null`. On a switch, `selectedId` is kept if the task has a row in the new view's period (in the list: on the focused day). Otherwise it becomes the focused day's first row.
- **Grid keys** (one `svelte:window` handler in `CalendarGrid`, ignored in text fields like today's):
  - j/↓ and k/↑ move within the focused cell's rows and stop at the ends. In a capped cell, the "+N more" button is the stop after the last shown row.
  - Shift+←/→ select the previous or next day, and Shift+↑/↓ move ±7 days (month only). Each calls `view.focusDay`, so the period follows.
  - `n` opens the cell's `NewTaskLine`. `/` opens `Filter`.
  - Enter edits (or toggles "+N more"). Shift+Enter shows notes. `x`, `s`, Space, `p`/`P` and Cmd+Backspace go through `RowActions`.
  - Alt+↑/↓ use `keyboardDrop` + `planMove` over the focused cell's `dayOrder` with one move session, as in the list.
  - Esc collapses an expanded week first, then behaves as in the list.
- **Global keys** (App): Cmd+Z/Cmd+Shift+Z, `h`, `t` → `view.home()`, ←/→ **without Shift** → `view.step` (App's handler gains `!e.shiftKey` for arrows, so Shift+←/→ only reach the grid's day selection; e2e asserts Shift+→ on Sunday selects next Monday and moves one week, not two), and `w`/`m`/`L` → `view.switchTo` (each only without modifiers other than Shift for `L`). Pressing the current view's key does nothing.
- **Month cap**: `MONTH_CAP = 4` rows. A cell with more rows shows 4 plus "+N more" (`<button aria-expanded>`, text "+N more"; N counts hidden rows after show-completed and the filter). Expanding a week sets `expandedWeek` (an index), which lifts the cap for its seven cells. Week view passes `cap = null`.
- **Drops**: one `monitorTasks` in `CalendarGrid`.
  - A row target uses `planCellDrop(source, drop, cellDay, dayOrder(cellDay, today), dayTasks)`.
  - A day target, or a row target below the last shown row of a capped cell, uses `planAppend`.
  - `store.move(id, target)` then runs between `flip.before()` and `flip.play()`, which `relocated` triggers.
  - The indicator is the row's existing `drop` prop. A day target highlights the cell (`--surface-hover`).
- **Adding in a cell**: `store.add(title, toPbDate(day))` (end of day), chained adds use `after = the last added`, as in `submitBelow`. A click on a cell's empty area calls `focusDay(day)` and opens the line.
- **Loading ahead**: an `$effect` in App runs `store.coverRange(addDays(period.from, -span), addDays(period.to, span))`, where `span` = 7 for a week and 42 for a month (one full grid each side). The list keeps `cover(focused)`.

## API design
No shape change. `MoveTask`'s doc comment gains one sentence: a move to another day moves the task's subtasks with it. `buf breaking` stays clean, and the change regenerates the Go, TS and OpenAPI docs. The issue's scope mentions server-side bounds on range spans (ADR 0011). That is a pre-existing gap and is not in this spec: see Risks.

## Data model & migrations
None. Subtasks already store `day`. The cascade only rewrites rows that exist.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Per-day projection with carry and completion rules | **Extend** | `TaskStore.dayOrder/forDay/dayTasks` + `#index` | The semantics are exactly the cells'. The index fixes 42 full scans per render (AC-6) without changing the signatures or `TaskList` |
| Range prefetch | **Extend** | `TaskStore.coverRange` (`cover` delegates) | `cover` is ADR 0011's prefetch helper. A grid needs an explicit span |
| Grace period | **Extract** | `Grace` (from `TaskList`) | The grid would copy it, and AC-26 needs it to survive a switch |
| `/` filter | **Extract** | `Filter` + `CommandBar` (from `TaskList`) | AC-27: one filter across views. The grid would copy the bar |
| Row intents | **Extract** | `rowActions` (from `TaskList`) | The grid would copy about 90 lines of status, priority, delete and commit logic |
| New-task line | **Extract** | `NewTaskLine` (from `TaskList`) | The cell's end-of-day line is the same control |
| Task row | **Extend** | `TaskRow` `compact`, `echo` | ADR 0008: cells render the same row, so every row action works in place |
| Drag/drop | **Extend** | `dnd.ts` day target (reserved at `dnd.ts:33,36`) | ADR 0007: one drag mechanism |
| Landing rule | **Extend** `planCellDrop` (delegates to `planMove` for own-day drops) + `planAppend` | `order.ts` | ADR 0017. `planMove`'s group rule is shaped for the list: it doesn't adopt the cell's day for a drop among the carried or completed-elsewhere block |
| Move motion | **Extend** | `flip.ts` `relocated` | `createFlip` is container-agnostic. Only the trigger is list-shaped |
| Date math | **Extend** | `day.ts` | No week or month helpers exist |
| Prefs | **Extend** | `prefs.ts` choice variant | The only localStorage access |
| Today / undo / rollback notice / pending overlay | **Reuse** | `Today`, `UndoMirror`, `TaskStore.move` | They already work across days |
| Move subtasks with parent | **Extend** | `Service.MoveTask` + `descendants` | A multi-task `step` exists. There's no new command |
| Keyboard selection model | **New** (grid only) | `CalendarGrid` | The list's flat-index model doesn't fit a 2-D grid. Only the actions are shared, through `rowActions` |
| Not reused | — | the `Popover` / `LinkPopover` listed in abstractions.md | They are only on the unmerged dependencies branch, and the grid needs no popover |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| UI reaches the core only through `api/client.ts` | All new UI code goes through `TaskStore` |
| Views are projections of one store (`TaskStore` is the source of truth) | Cells read `forDay`. `ViewState`/`Grace`/`Filter` hold only view state, never task data |
| Optimistic mutations, rollback with a quiet notice (ADR 0011/0014) | Drops and adds use the existing `move`/`add` ops. The `move` prediction now also carries subtasks |
| Moves: the UI interprets drops, the core checks neighbours (ADR 0017) | `planAppend` lives in `order.ts`. The core is unchanged except for the subtask invariant |
| One drag mechanism (ADR 0007) | `dnd.ts` extended with its reserved day target |
| Core owns rules; `apply` is the single write path | The cascade is built inside `MoveTask` as one `step` through `apply` |
| Prediction mirrors change with the Go rule | The `move` prediction mirrors the cascade, with a cross-checked unit test |
| Tokens only, motion on transform/opacity, reduced motion | New tokens in `tokens.css`. FLIP reused |
| No modals, no loading states, no page buttons (tenets 1, 2, 9) | Overflow expands in place. Neighbours are prefetched. Tabs and ‹ › only change the view or period |
| ADRs committed in `docs/adr` | ADR 0019 (number re-checked) |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1, AC-2 | App keys, `ViewTabs`, `ViewState.switchTo`, `CalendarGrid`, `day.ts` | e2e (`calendar-views.spec.ts`), unit (`day.test.ts`, `view.test.ts`) |
| AC-3 | `ViewState` (offset kept), `CalendarGrid` selection | e2e, unit |
| AC-4 | App keydown + `isTextField` | e2e |
| AC-5 | `prefs.ts` choice, `ViewState` | e2e (reload), unit |
| AC-6 | `TaskStore.#index`, one mounted view | e2e `@perf` (`calendar-perf.spec.ts`, 1,000 API-seeded tasks, switch measured to the next frame), unit benchmark-style test of `forDay` × 42 |
| AC-7, AC-8, AC-9 | `DayCell` rows, `forDay`, `TaskRow` `carried`/`echo`, `monthGrid` | e2e, unit (`tasks.test.ts` index ≡ old scan, table over carry/completed/subtask shapes) |
| AC-10 | `DayCell` cap, `CalendarGrid.expandedWeek` | e2e |
| AC-11, AC-12, AC-13 | `ViewState.step`, `addMonths`, `coverRange` | e2e (tasks seeded ±2 months, `answers` shows they were fetched before the step), unit (`addMonths` Jan 31 → Feb 28/29, `coverRange` slices) |
| AC-14 | `CalendarGrid` keys | e2e |
| AC-15 | `rowActions` + `TaskRow compact` in `DayCell` | e2e, unit (`actions.test.ts`) |
| AC-16 | `NewTaskLine` in `DayCell`, `store.add(day)` | e2e |
| AC-17, AC-19, AC-20 | `dnd.ts`, `planMove` cross-cell, `flip.relocated` | e2e (`calendar-drag.spec.ts`), unit (`order.test.ts`, `flip.test.ts`, `dnd` resolve) |
| AC-18 | `dayDropTarget`, `planAppend` | e2e, unit |
| AC-21 | existing undo/`UndoMirror` | e2e (no reload between steps) |
| AC-22 | `dnd.ts` canDrop (done && other day) | e2e, unit |
| AC-23 | `planMove` with a carried source, `echo` rows | e2e |
| AC-24 | `Service.MoveTask` + `descendants`, store prediction | **core unit test** `TestMoveTaskCarriesSubtasks` (+ undo/redo). The public API can't create a subtask until #8, so the acceptance README names that test (project learning: "an AC case the public API can't set up names the unit test"). A UI prediction unit test covers the store side |
| AC-25 | existing rollback via `failNextWrites` | e2e |
| AC-26 | `Grace` shared, `showCompleted` | e2e, unit (`grace.test.ts`) |
| AC-27 | `Filter` shared, `DayCell` count | e2e, unit (`filter.test.ts`) |

Acceptance folder: `test/acceptance/calendar-views/` with a README listing every AC and where it is tested. It has one Go acceptance test: cross-day `MoveTask` to an empty day, and append-after-last on a non-empty day, through the client (the API side of AC-17/AC-18). AC-24 points to the core unit test.

## Security considerations
No new trust boundary, input or RPC. The cascade runs under `Service.mu` inside the existing validated `MoveTask`. The view preference is a closed enum read through `loadPrefChoice`: an unknown stored value falls back to "list".

## Alternatives considered
### A separate compact cell item instead of `TaskRow`: rejected
It fits narrow cells more easily, but it breaks ADR 0008 and spec AC-15: every row action and in-place edit would need a second renderer. `compact` keeps one renderer.
### Keep all three views mounted and hide two: rejected
It would make switching cheaper, but there would be three `svelte:window` key handlers and three drag monitors. Duplicate `option`/`heading` roles would also break existing strict e2e locators. Mounting one view, with the per-day index, keeps the switch within 50 ms.
### Infinite vertical scroll for week and month: rejected
The spec settled period stepping.
### A server range-index RPC or a span-capped `GetSnapshot` in this feature: rejected (deferred)
`coverRange` reuses the existing paginated `GetSnapshot` slices. Bounding the span server-side is an ADR 0011 gap that predates this feature. It isn't needed for any AC and would add an API change: see Risks.
### Move subtasks in the UI with one `MoveTask` per child: rejected
`MoveTask` rejects subtasks, it would be N undo steps, and it would break the core-owns-rules tenet.

## Risks & open points
- **Window width.** The default window is 780 px, so grid columns are about 105 px with `main.wide`. At the 420 px minimum they are about 55 px: compact rows show only the check and a few characters. This is accepted for now. design.md records that grids use the full window width (an exception to 720 px). **Closed in slice 9 (AC-28):** each view fits its window (list 784×720, week 1520×860, month 1600 × 1000/1150 capped to the work area), recorded in docs/design.md.
- **Tenet 4 keyboard parity for move-to-another-day.** The user chose no dedicated key (settled). Until scheduling (#9) lands `d`/`p`, keyboard users can't move a task to another day. ADR 0019 records this deliberate, temporary exception.
- **E2E locator collisions** were checked:
  - Tab names "List view"/"Week view"/"Month view" are new (no collision with "Today", "Previous day", etc.).
  - ‹ › become "Previous week/month" and "Next week/month" only in grid modes. The list keeps "Previous day"/"Next day".
  - The grid adds no `heading` role: the period label is a plain `<span aria-live>` in grid modes, and the list keeps its `h1`.
  - Cell listboxes are named by `longDay` ("Tuesday, December 1"), which doesn't contain "Tue, Dec 1" or "Tasks".
  - The "Today" header button keeps its single instance. The today marker is a class, not a button.
- **Dependencies (#27) merging first** adds blocked glyphs and `l` on rows. `compact` must hide its link affordances too. The plan's sync step re-checks this.
- **Subtasks (#8)**: cells render collapsed parents through `TaskRow`. Expanding a parent in a cell shows its subtasks in the cell. No extra work here.
- **Midnight in a grid.** The focused day stays `today + offset`, as in the list, so at midnight a grid focused on a week's last day (or a month's) shifts to the next period without any user action. This is accepted for consistency with the list. With `offset = 0` it is the desired behaviour (today moved).
- **ADR 0011 span bound** remains unenforced server-side. Filed as a follow-up issue at the plan gate rather than built here.
- **Perf AC-6** relies on the index plus one mounted view. If the 50 ms budget fails at 1,000 tasks, the fallback is to virtualise month cells beyond the cap (render only capped rows, which `MONTH_CAP` already does).

## Window fit (added during build, user request; AC-28, slice 9)
- **Where:** a small UI module `ui/src/lib/windowfit.ts` behind a seam (tenet 10): `fittedSize(mode, period, workArea) → {width,height}` is pure; `fitWindow(mode, period)` reads the current screen (`@wailsio/runtime` `Window.GetScreen`, `Size`, `Position`), computes the target, keeps the current center, clamps the rect to `WorkArea`, then calls `SetSize`/`SetPosition`. Errors are swallowed quietly (no runtime in e2e/browser), like the existing `Window.Show()` call. No Go/API change; `main.go` keeps 780×680 as the hidden pre-paint size and lowers nothing.
- **Sizes** are derived from layout constants, not measured DOM, so they are deterministic and testable: list = 720 px column + gutters (about 760 wide), height as today; week = enough for six narrow columns of readable compact rows plus the 3.2 focus column (about 1,280 × 760); month = week-number column + 5 weekday + 2 weekend cards at a readable card width, height from the grid's week count (5 or 6) × capped card height + header (about 1,180 × 820–940). Final numbers are tuned in the real app at slice 9 and recorded in docs/design.md.
- **When:** `App` calls `fitWindow` from an `$effect` on `view.mode` (and on the month's week count, so a 6-week month grows), after the view renders: the switch's 50 ms budget is unaffected (fire-and-forget). On launch it runs before `Window.Show()` so the window first appears at the right size. Same mode → no call.
- **Manual resize:** not remembered (user choice); the next switch refits.
- **Motion:** macOS `setFrame` without animation; no reduced-motion branch needed.

## Scroll regions (added after review, user request; AC-29, slice 10)
- `App`'s layout becomes a full-height flex column (`100vh`, no document scroll): fixed chrome (command bar, header, weekday row) → one `overflow:auto` content region per view (`min-height:0`, `flex: 0 1 auto` so a short list lets the footer sit right under it) → the `Hints` footer. `CommandBar` stops being `position: sticky`.
- Week (user choice after slice 10, settled.md): each day column is its own scroll region (ScrollRegion `fill`, inside DayCell, below the heading, which stays outside the scroll). Scrolling the busy focus column leaves the other days' rows in place. The week grid fills the height between header and hints (`flex: 1; min-height: 0`), so every column is window-tall. Keyboard selection scrolls within the selected cell's column; drag edge-scroll works per column; the view-switch reset scrolls every region to the top, then the selected row into view within its column. Month: the week rows scroll together in one region under the fixed (sticky) weekday row.
- Everything that scrolled the document now targets the region: the view-switch reset and the post-resize reset (slice 9), `scrollIntoView` of the selection, `Reveal`, the "+N more" expansion.
- Drag: a drag near the region's top/bottom edge scrolls it (WebKit native drag doesn't auto-scroll an inner overflow). Prefer pragmatic's auto-scroll package if it can be added under the pinning rule; otherwise a small rAF edge-scroll in the drag monitor.
- AC-28 sizes are re-checked: the month's fitted height already includes header + footer chrome.

## Proposed ADRs
- **ADR 0019 Calendar views** (amends 0007, 0008, 0013 and 0017): one mounted view at a time over shared `ViewState`/`Grace`/`Filter`. Weeks start Monday. Month cells are cards capped at 4 rows with in-place week expansion; week view widens the focused column; the selector is glyph toggles. Carried tasks show in their own cell and in today's. `TaskRow` gains `compact`. Keys `w`/`m`/`L`. Drag to another day via the `dnd.ts` day target. Moving a task to another day carries its subtasks. **Tenet 4 exception:** no dedicated move-to-another-day key. The keyboard path is scheduling's `d`/`p` (#9). Amendments, each with its status line updated in the same change: **0008** (implemented; rows gain `compact`), **0007** (the "every drag has a keyboard equivalent" decision has a temporary exception for move-to-another-day until #9), **0017** (a move to another day rewrites the task and its descendants, not one row; architecture.md:43 too), **0013** (same-session move steps merge their after maps by union).
