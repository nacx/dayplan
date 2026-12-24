# Design: Unified task filters (priority + status) on mac and Android
Spec: ./spec.md · Exemplar feature: priority-filter (`a65ed2d`, #46) for mac; android-today's
show-completed + grace (`TodayViewModel` `grace`/`startGrace`, `TodayRows.rows`) for Android.
Revision 3: architecture critique r1 (ARCH-1…11) and r2 (ARCH-1…7) addressed.

## Overview
Filtering stays a **client-side projection** of the tasks each app has already loaded. No API,
core or bridge change.

- **mac** replaces the one-level `PriorityFilter` with an App-owned `TaskFilters` class: two sets
  (priorities, statuses), multi-select, the filter grace (today's `prioGrace`) and an "added" keep
  set.
  - It is passed to `TaskList` and `CalendarGrid` where `prio`/`prioGrace` go today.
  - `PriorityCounter` moves into a new **`FilterStrip`** under the header. The strip holds
    `PriorityCounter` (now multi-select), a new `StatusCounter` (7 status glyphs with counts) and a
    Clear button.
- **Android** gets the same model in Kotlin. `TaskFilters` (two sets) and pure matching and counts
  over the predicted `DayTask`s are held in memory by `TodayViewModel`. `rows()` takes the filters
  and emits context rows. The UI adds a filter button with a badge, summary chips and a
  **`FilterSheet`** (a Material 3 `ModalBottomSheet`). "N done" leaves the count line and becomes
  the sheet's Show completed switch.
- **One rule, two implementations, one fixture.** The match and count rule is written twice (TS
  and Kotlin, both presentation), so both suites read one table, `test/fixtures/filters.json`, as
  they do with `drops.json`. ADR 0047 records this refinement of ADR 0039/0028 (ARCH-5).
- **Rows leaving a filter: a match diff with a pending baseline** (ARCH-1/2/3).
  - Each mounted view keeps a **baseline**: the IDs of its tasks that matched at the last diff.
  - The row predicate still shows an ID that is in the baseline but no longer matches ("pending").
    So the **first** render after any change keeps the leaving row, by any route: an edit, a
    cascade, an unblocking prerequisite, a sync. The row is never torn down and rebuilt.
  - A pre-render step then starts the **filter grace** for each pending ID and moves the baseline
    forward. On mac this is a view `$effect.pre`; on Android it is an `onEach` step on the state
    upstream before `stateIn`, so it runs only while the screen collects.
  - The baseline is **scoped**: scope = view mode + day or period + the filter selection. A new
    scope (navigation, or any filter toggle) only re-seeds the baseline and clears the filter grace.
    There is no imperative "reset", so it can't race the async flow.
  - Only IDs still present in the scope's tasks are diffed: `baseline ∩ present − matched`. Deleted
    or moved tasks start no grace.
  - An ID that matches again during its grace, for example after undo, has its grace cancelled.
  - The grace lasts as long as the platform's completion grace: 600 ms on mac, 2 s on Android.
  - When the grace ends, the **view's own `hideFiltered`** runs. On mac it checks whether the row
    is still visible (`matches || added`, with the grace minus the ID). Only if it isn't does it move
    the selection off (`moveOff`) or leave the cell edit (`leave`), as today's `hidePrio` guard
    does.
  - The **filter keep is separate from the completion keep**. It never un-hides a done row while
    show completed is off, as `prioGrace` today (learnings: grace keeps).
  - This replaces the per-action `prio.grace.start` in `cyclePriority`.

## Visual design
Prototype (private artifact): https://claude.ai/artifact/62xEoyVopUBZnpdN2mswpq. v1 is the 3+3
options; v2 is the chosen combination, approved by the user on 2026-12-23. The local copy is
`design-options.html` (v2), with `design-options-v1.html` beside it.

- **mac: M-B filter strip drawn as M-A's glyph counter.**
  - The header keeps "‹ day › · N open · N in progress · N done" and the view tabs. "N done" stays
    the show-completed toggle (`h`).
  - A strip under the header (`border-bottom: 1px solid var(--separator)`, padding
    `var(--space-2) var(--space-3)`) holds, in order:
    - the priority group: 4 dots with counts, PriorityCounter's look unchanged;
    - a 1 px separator;
    - the status group: 7 small checks (13 px, the row check's look scaled, glyphs 9 px), each with
      its count, in picker order To do … Blocked, Done;
    - `Clear ✕` at the end, only while a filter is active.
  - Each value is a button whose tooltip is its name. The active values are the
    `--surface-selected` pill (weight 600), and while a group has a selection its other values fade
    to 0.4.
  - Revised by the user on 2026-12-24 (settled): the strip is hidden at start; a filter icon after
    "N done" shows and hides it, accented with the number of chosen values while a filter is on.
    Clear is always in the strip, right after the last status, disabled while nothing is chosen.
    The header always shows "N in progress". Zeros stay in the strip so values keep their places;
    on a 420 px window it wraps.
- **Android: A-A filter sheet.**
  - The count line ends with a 40 dp filter button (a new `Glyphs.Filter` funnel). It is tinted
    with `primary` on the selected surface while active, and carries a badge with the number of
    chosen values.
  - While active, a row of **summary chips** sits under the count line: each chosen value with a ✕,
    and a tap drops it.
  - The sheet holds:
    - a "Filters" title with a Clear text button;
    - the Show completed switch, with its done count;
    - Priority: 4 chips, each a dot, the name and the count;
    - Status: 7 chips, each a status check, the short name and the count.
  - Chips are toggleable with `Role.Checkbox`. A chosen chip has a 10 % accent fill and a 1.5 dp
    accent ring, PriorityChoice's look.
  - Choices apply as you tap, with no Apply step. The sheet closes on scrim tap, swipe down or
    Back.
- **Both apps:**
  - Multi-select.
  - Done is a status value.
  - A context row (a non-matching parent of a matching subtask) is drawn at the existing dimmed
    alpha: mac `.ctx`, and Android's `DIMMED_ALPHA`.

## Diagrams

Placement. Legend: **new** = solid accent, **changed** = dashed accent, **existing** = grey.
```mermaid
flowchart LR
  classDef new fill:#fde7dd,stroke:#f2541b,stroke-width:2px
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#f4f4f5,stroke:#a1a1aa
  subgraph UI["ui/ (Svelte, mac)"]
    App["App.svelte\n(owns TaskFilters, digit keys, head)"]:::changed
    TF["task-filters.svelte.ts\nTaskFilters"]:::new
    FR["filter-rules.ts\nstatusMatches · filterMatches · filterCounts"]:::new
    Strip["FilterStrip.svelte"]:::new
    PC["PriorityCounter.svelte\n(multi-select)"]:::changed
    SC["StatusCounter.svelte"]:::new
    TL["TaskList.svelte"]:::changed
    CG["CalendarGrid.svelte"]:::changed
    ACT["actions.ts rowActions"]:::changed
    Store["stores/tasks.svelte.ts\nTaskStore.rows(showDone)"]:::changed
  end
  subgraph AND["android/ (Kotlin, Compose)"]
    VM["TodayViewModel\nfilters · filterKeep · baseline"]:::changed
    KF["today/Filters.kt\nTaskFilters · matches · filterCounts"]:::new
    Rows["TodayRows.rows()"]:::changed
    Scr["TodayScreen Header\nFilterButton · FilterSummary"]:::changed
    Sheet["today/FilterSheet.kt"]:::new
    WA["WeekAgenda"]:::changed
  end
  Fix["test/fixtures/filters.json"]:::new
  App --> TF --> FR
  App --> Strip --> PC
  Strip --> SC
  Strip --> TF
  TL --> TF
  CG --> TF
  TL --> ACT
  CG --> ACT
  TL --> Store
  CG --> Store
  VM --> KF
  VM --> Rows --> KF
  Scr --> Sheet
  Scr --> WA
  Scr --> VM
  FR -. "vitest reads" .-> Fix
  KF -. "JVM test reads" .-> Fix
```

Interfaces and implementations (TS left, Kotlin right).
```mermaid
classDiagram
  class TaskFilters_ts {
    +priorities: ReadonlySet~Priority~
    +statuses: ReadonlySet~StatusKey~
    +active: boolean
    +showsDone: boolean
    +togglePriority(p: Priority) void
    +toggleStatus(s: StatusKey) void
    +clear() void
    +matches(t: Task, blocked: Blocked) boolean
    +shows(t: Task, blocked: Blocked) boolean
    +noteAdded(id: string) void
    +forgetAdded() void
    +track(scope, present, matched, onhide) void
    +selectionKey: string
  }
  class Grace {
    +start(id, onhide?) void
    +cancel(id) void
    +clear() void
    +dispose() void
    +leaving: ReadonlySet~string~
  }
  class filter_rules_ts {
    <<module>>
    +statusMatches(t, s, blocked) boolean
    +filterMatches(t, f, blocked) boolean
    +filterCounts(tasks, f, blocked) FilterCounts
  }
  class TaskFilters_kt {
    <<data class>>
    +priorities: Set~Priority~
    +statuses: Set~Status~
    +active: Boolean
    +count: Int
    +toggle(p: Priority) TaskFilters
    +toggle(s: Status) TaskFilters
  }
  class Filters_kt {
    <<file>>
    +statusMatches(t: DayTask, s: Status) Boolean
    +TaskFilters.matches(t: DayTask) Boolean
    +filterCounts(tasks: List~DayTask~, f: TaskFilters) FilterCounts
  }
  class TodayViewModel {
    +toggleFilter(p: Priority)
    +toggleFilter(s: Status)
    +clearFilters()
  }
  TaskFilters_ts --> Grace : filter grace (owned)
  TaskFilters_ts --> filter_rules_ts : uses
  Filters_kt --> TaskFilters_kt : rule
  TodayViewModel --> TaskFilters_kt : MutableStateFlow
  TodayViewModel --> Filters_kt : matched, counts
  TaskList --> TaskFilters_ts : shows · track
  CalendarGrid --> TaskFilters_ts : shows · track
```

mac, the main flow (AC-1, AC-10): filtering, then a row leaving the filter by a status change.
```mermaid
sequenceDiagram
  actor U as User
  participant S as StatusCounter
  participant F as TaskFilters (App)
  participant L as TaskList
  participant St as TaskStore
  U->>S: click "Needs follow-up"
  S->>F: toggleStatus("followup")
  F->>F: forgetAdded() (the selection is part of the scope)
  L->>F: $effect.pre: track(scope incl. selection, matchedIds, hideFiltered): new scope, seed baseline
  U->>L: Space on a follow-up row
  L->>St: setPhase(id, DOING) via rowActions
  St-->>L: tasks change, rows re-derive with shows()
  Note over L: id in baseline, not matching: pending, still shown (same node)
  L->>F: $effect.pre: track(scope, matchedIds, hideFiltered)
  F->>F: grace.start(id, () => hideFiltered(id)), baseline = matchedIds
  Note over F: 600 ms later the grace ends
  F->>L: hideFiltered(id): still visible? else moveOff(selection)
```

Android, the main flow (AC-15/16/17, AC-10) and the reminder path (AC-24).
```mermaid
sequenceDiagram
  actor U as User
  participant Sh as FilterSheet
  participant VM as TodayViewModel
  participant R as rows()
  participant C as leave step (onEach)
  U->>Sh: tap "High", tap "Blocked"
  Sh->>VM: toggleFilter(Priority.HIGH), toggleFilter(Status.BLOCKED)
  VM->>VM: filters updated, added reset (new scope: baseline re-seeded, filterKeep jobs cancelled)
  VM->>R: rows(predicted, …, filters, filterKeep, baseline, added)
  R-->>VM: rows + context rows, Ready(filters, filterCounts, matched)
  U->>VM: setStatus(id, DOING)
  VM->>R: predicted view: id pending (in baseline, not matching), still shown
  C->>VM: onEach before stateIn: same scope, id in baseline ∩ present − matched
  VM->>VM: filterKeep += id (job: GRACE_MS), baseline = matched
  Note over VM: 2 s later filterKeep -= id, the row hides
  U->>VM: revealOnToday(id) from a reminder
  alt the active filters hide id
    VM->>VM: clearFilters()
  end
  VM-->>U: day shows, row revealed and flashed
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `ui/src/lib/filter-rules.ts` | UI pure helper (no store import) | new | `statusMatches`, `filterMatches`, `filterCounts`: the one TS copy of the rule. Its header comment states its role apart from `filter.svelte.ts` (`/` text) and `task-filters.svelte.ts` (state) (ARCH-11) |
| `ui/src/lib/task-filters.svelte.ts` | UI state class, App-owned | new (replaces `priority-filter.svelte.ts`) | priority and status sets, toggles, clear, `matches`/`shows`, the filter `Grace`, the added set, the baseline and `track` |
| `ui/src/lib/priority-filter.svelte.ts` (+test) | UI | **removed** | superseded |
| `ui/src/lib/priority.ts` `priorityCounts` (+test cases) | UI | **removed** (ARCH-9) | its two callers move to `filterCounts`. `PriorityCounts` (the type) and `PRIORITY_KEYS` stay |
| `ui/src/lib/components/FilterStrip.svelte` | UI component | new | the strip: PriorityCounter, separator, StatusCounter, Clear |
| `ui/src/lib/components/StatusCounter.svelte` | UI component | new | 7 status buttons (StatusCheck + count), `aria-pressed`, fade while active |
| `ui/src/lib/components/StatusCheck.svelte` | UI component | new (extract) | the decorative status check (box + `StatusGlyph`) at a size; used by StatusMenu and StatusCounter |
| `ui/src/lib/components/PriorityCounter.svelte` | UI component | changed | `active: ReadonlySet<Priority>`; always rendered (in the strip), 0 counts included |
| `ui/src/lib/components/StatusMenu.svelte` | UI component | changed | uses `StatusCheck` instead of its copy of the check CSS |
| `ui/src/App.svelte` | UI root | changed | owns `filters`. Digit keys call `togglePriority`. The `head` snippet takes `FilterCounts` and renders `FilterStrip` under the header. It calls `filters.forgetAdded()` when `view.focused`, the mode or the period changes |
| `ui/src/lib/components/TaskList.svelte`, `CalendarGrid.svelte` | UI views | changed | `prio`/`prioGrace` become `filters`, and `prioHit` becomes `filters.shows`. The views compute counts with `filterCounts` (inputs below). `matchedIds` and `presentIds` are `$derived` sets, and `$effect.pre` calls `track(scope, presentIds, matchedIds, hideFiltered)`. `hideFiltered` replaces `hidePrio` and keeps its guard. The completion grace's `hide` is unchanged. CalendarGrid passes `filters.showsDone` to `forDay`. Esc and `onclear` call `filters.clear()`. The add sites stop passing the level and call `noteAdded`. Reveal clears hiding filters |
| `ui/src/lib/stores/tasks.svelte.ts` `TaskStore.rows`, `TaskStore.forDay` | UI store | changed (r1 ARCH-6, r2 ARCH-4) | both gain a trailing `showDone = false`. `rows` forwards it to `tree.ts` as `RowOpts.showDone`, and `forDay` ORs it with `showCompleted`, so the calendar cells show done tasks under a Done filter |
| `ui/src/lib/tree.ts` | UI pure | changed | `RowOpts.showDone?: boolean` |
| `ui/src/lib/actions.ts` | UI | changed | `rowActions` drops the `prio` param and the `cyclePriority` grace start |
| `android/.../today/Filters.kt` | Android presentation | new | `TaskFilters`, `statusMatches`, `matches`, `FilterCounts`, `filterCounts` over predicted `DayTask`s (ARCH-4) |
| `android/.../today/TodayRows.kt` `rows()` | Android presentation | changed | new parameters **appended after `cache`** (ARCH-8); context rows; matching subtasks under collapsed parents; pending rows |
| `android/.../today/TodayUiState.kt` | Android | changed | `Ready.filters`, `Ready.filterCounts`, `Ready.matched` (not rendered, feeds the leave collector); `RowUi.context`; `DaySection.filtered` (ARCH-10) |
| `android/.../today/TodayViewModel.kt` | Android VM | changed | the `filters`, `filterKeep` (+ jobs), scoped `baseline` and `added` flows; `toggleFilter`, `clearFilters`; the leave step (`onEach` before `stateIn`); `added` reset on navigation; reveal clears hiding filters |
| `android/.../today/TodayScreen.kt` | Android UI | changed | count line: done toggle removed; `FilterButton` + `FilterSummary`; "No matching tasks"; context-row alpha |
| `android/.../today/FilterSheet.kt` | Android UI | new | `ModalBottomSheet`: switch, priority chips, status chips, Clear |
| `android/.../today/WeekAgenda.kt` | Android UI | changed | a "No matching tasks" item when `section.filtered && section.rows.isEmpty()` |
| `android/.../today/Glyphs.kt` | Android UI | changed | `Glyphs.Filter` (funnel) |
| `test/fixtures/filters.json` | shared fixture | new | rule cases for `filter-rules.test.ts` and `FiltersTest.kt` |
| `docs/architecture.md` (`:62-66` filters, Android row), `docs/design.md`, `website/docs/mac/filtering.md`, `website/docs/android/overview.md`, `docs/adr/0047-unified-task-filters.md` | docs | changed/new | ARCH-5 |

## Interfaces & contracts

### TypeScript (mac)
```ts
// ui/src/lib/filter-rules.ts — the priority/status filter RULE (pure; never imports the store).
// Not the `/` text filter (filter.svelte.ts) nor the filter STATE (task-filters.svelte.ts).
import { Priority, type Task } from "../gen/dayplan/v1/planner_pb";
import type { PriorityCounts } from "./priority";
import type { StatusKey } from "./status";

/** Whether an unfinished BLOCKED_BY prerequisite blocks `t` (bound to TaskStore.blocked). */
export type Blocked = (t: Task) => boolean;

/** The selected values; an empty set leaves that dimension off. */
export type FilterSel = {
  readonly priorities: ReadonlySet<Priority>;
  readonly statuses: ReadonlySet<StatusKey>;
};

export type FilterCounts = { priority: PriorityCounts; status: Record<StatusKey, number> };

/** Blocked also matches an open link-blocked task; Done matches only done tasks; a done task matches nothing else. */
export function statusMatches(t: Task, s: StatusKey, blocked: Blocked): boolean;
/** OR within a dimension, AND across; true when nothing is selected. */
export function filterMatches(t: Task, f: FilterSel, blocked: Blocked): boolean;
/**
 * Over top-level `tasks`, **done ones included** (the caller filters `/` only).
 * Priority: open tasks (plus done while Done is selected) passing the status selection.
 * Status: open tasks in that status (done tasks for Done) passing the priority selection.
 */
export function filterCounts(tasks: Iterable<Task>, f: FilterSel, blocked: Blocked): FilterCounts;
```

```ts
// ui/src/lib/task-filters.svelte.ts — App-owned filter STATE; replaces PriorityFilter.
export type OnHide = (id: string) => void;

export class TaskFilters implements FilterSel {
  /** `grace` is the filter grace (today's prioGrace instance), never the completion grace. */
  constructor(grace: Grace);
  get priorities(): ReadonlySet<Priority>;
  get statuses(): ReadonlySet<StatusKey>;
  get active(): boolean;
  /** Done is selected: done rows show whatever show completed is (AC-25). */
  get showsDone(): boolean;
  /** Toggle one value (multi-select). Clears the added set (the new selection is a new track scope). */
  togglePriority(p: Priority): void;
  toggleStatus(s: StatusKey): void;
  /** Clears both dimensions (Esc, Clear, reveal); a no-op when nothing is active. */
  clear(): void;
  /** Passes the filters (no keep). */
  matches(t: Task, blocked: Blocked): boolean;
  /**
   * The views' `also`: matches, or in the filter grace, or added while filtered, or pending (in the
   * baseline of the current scope and not yet diffed). Done rows still go through rows()'s
   * show-completed rule; this never un-hides them.
   */
  shows(t: Task, blocked: Blocked): boolean;
  noteAdded(id: string): void;
  forgetAdded(): void;
  /**
   * Called from the mounted view's `$effect.pre`, declared above anything that reads `shows`.
   * - `scope` is the view's key: mode, day or period, and the selection (`selectionKey`).
   * - On a new scope it clears the filter grace and only sets the baseline.
   * - Otherwise, while `active`, each ID in `baseline ∩ present − matched` gets
   *   `grace.start(id, () => onhide(id))`, restarted if already running.
   * - Each ID in `matched` whose grace is running gets `grace.cancel(id)` (undo, re-match).
   * - Then baseline = matched. The baseline is read through `untrack`, so the effect doesn't depend
   *   on its own write.
   * - `onhide` is required (`hideFiltered`). The view hides only if `!(matches(t) || added.has(id))`,
   *   with the grace minus `id`, and only then moves the selection or edit off.
   */
  track(scope: string, present: ReadonlySet<string>, matched: ReadonlySet<string>, onhide: OnHide): void;
  /** A stable key of the selection, part of every view's track scope. */
  get selectionKey(): string;
}
```
- **Inputs to the counts** (ARCH-6):
  - TaskList takes `store.dayOrder(day, today)` top-level, filtered by `filter.matches` (`/`).
  - CalendarGrid takes the period's unique top-level tasks from `store.dayOrder` per day (done
    included), filtered by `/`.
  - `forDay` drops done tasks, so it is not used for counts.
- `matchedIds`:
  - TaskList: the IDs, subtasks included, of `store.dayOrder(day, today)` that pass
    `filters.matches` and `/`.
  - CalendarGrid: the same over the period's tasks.
- `presentIds` are all the IDs in the view's tasks; `matchedIds` is the subset passing the filters
  and `/`.
- `hideFiltered(id)` hides only when `!(filters.matches(t) || added)`, with the grace minus `id`
  (r2 ARCH-3):
  - TaskList passes that predicate to `moveOff`;
  - CalendarGrid calls `leave(id)` only when it is false.
- `TaskStore.rows(day, keep, today, query, also, showDone = false)` with `RowOpts.showDone`, and
  `TaskStore.forDay(day, keep, today, showDone = false)`.
- Props:
  - `PriorityCounter`: `{ counts: PriorityCounts; active: ReadonlySet<Priority>; ontoggle: (p: Priority) => void }`;
  - `StatusCounter`: `{ counts: Record<StatusKey, number>; active: ReadonlySet<StatusKey>; ontoggle: (s: StatusKey) => void }`;
  - `FilterStrip`: `{ counts: FilterCounts; filters: TaskFilters; onclear: () => void }`;
  - `StatusCheck`: `{ status: StatusKey; size?: "row" | "small" }`.

  Callbacks are required (no `cb?.()`).
- ARIA:
  - groups are `role="group"`, named "Filter by priority" and "Filter by status";
  - each button is named "Filter by Needs follow-up: 2 tasks", with `aria-pressed`;
  - its tooltip is the status name, or "High priority (3)".
- The `header` snippet type in TaskList, CalendarGrid and App (4 sites) becomes
  `Snippet<[StatusCounts, FilterCounts]>`.

### Kotlin (Android)
```kotlin
// android/app/src/main/java/dev/nacx/dayplan/today/Filters.kt — presentation only (ADR 0047 refines 0039).
data class TaskFilters(
    val priorities: Set<Priority> = emptySet(),
    val statuses: Set<Status> = emptySet(),
) {
    val active: Boolean get() = priorities.isNotEmpty() || statuses.isNotEmpty()
    val count: Int get() = priorities.size + statuses.size
    fun toggle(p: Priority): TaskFilters
    fun toggle(s: Status): TaskFilters
}

data class FilterCounts(val priority: Map<Priority, Int>, val status: Map<Status, Int>)

/** Over the predicted view's DayTask (phase, priority, blocked_by_prerequisite). */
fun statusMatches(t: DayTask, s: Status): Boolean
fun TaskFilters.matches(t: DayTask): Boolean
/** Top-level tasks of the view before the show-completed filter; the week: every day's tasksList deduped by id. */
fun filterCounts(tasks: List<DayTask>, f: TaskFilters): FilterCounts
```
- `rows(view, showCompleted, keep, now, zone, cache, filters = TaskFilters(), filterKeep =
  emptySet(), pending = emptySet(), added = emptySet())`. The new parameters are appended, so
  positional callers compile unchanged.
  - A top-level task or subtask is **hit** when it matches, or is in `filterKeep`, `pending` or
    `added`.
  - Done rows follow `showCompleted || keep || (Done selected)`. `filterKeep` never un-hides them.
  - A non-hit parent with hit subtasks becomes a context row (`RowUi.context = true`), with only
    those subtasks under it, even when collapsed.
  - `context` is set on a copy **after** `RowCache`, so it is never cached.
- `pending` is `baseline ∩ present − matched` on the same scope (empty on a new scope): rows still
  shown until the leave step starts their grace.
- **Memo key** (r2 ARCH-6): rows, `matched`, `present` and `pending` come from one `memo` keyed on
  `(view, edits, shown, keep, now, filters, filterKeep, baseline, added)` for the day and for the
  week.
- `TodayUiState.Ready` gains `filters: TaskFilters = TaskFilters()`, `filterCounts: FilterCounts`
  `matched` and `present: Set<String> = emptySet()` (computed in the same derivation as the rows,
  from the predicted view, and not rendered), and `scope: String` (mode + day or week start +
  `filters`). `DaySection` gains `filtered: Boolean = false`.
- `TodayViewModel`:
  - Public: `toggleFilter(p: Priority)`, `toggleFilter(s: Status)`, `clearFilters()`.
  - Private:
    - `filters: MutableStateFlow<TaskFilters>`, `filterKeep: MutableStateFlow<Set<String>>` with
      `filterJobs`, `baseline: MutableStateFlow<Pair<String, Set<String>>>` (scope to IDs), and
      `added: MutableStateFlow<Set<String>>`.
    - These join the `state` combine through the nested `Overlay` (the 5-input combine is full).
  - **The leave step** (r2 ARCH-1) is `.onEach { leaveDiff(it) }` between `combine { … }` and
    `.flowOn(calls).stateIn(viewModelScope, WhileSubscribed(5_000), …)`. So it runs only while the
    screen collects, and writes `filterKeep`/`baseline` outside the combine lambda. `leaveDiff(r)`
    does the following:
    - A new `r.scope` (day, week start, mode or filter selection) cancels `filterJobs`, clears
      `filterKeep` and sets `baseline = r.scope to r.matched`.
    - On the same scope, while `filters.active`:
      - each ID in `baseline ∩ r.present − r.matched` gets a `GRACE_MS` job (`filterKeep += id`,
        then `-= id`), restarted if one is running;
      - each ID in `r.matched` with a running job has that job cancelled and leaves `filterKeep`.
    - Then `baseline = r.scope to r.matched`.

    Because the selection is in the scope, a toggle needs no imperative baseline reset (r2 ARCH-2).
  - `toggleFilter`, `clearFilters`, `go`, `goToday`, `pick` and `showMode` reset `added`.
- `TodayTags` gains `filterButton`, `filterSheet`, `filterChip(value)`, `filterSummary(value)`,
  `filterClear` and `noMatches`. `Glyphs.Filter` is the funnel.
- Android has no row selection to move. A hidden row simply leaves, and TalkBack focus falls back
  as it does for a completed row.

### Fixture
`test/fixtures/filters.json` holds `{ "cases": [ { "name", "tasks": [{id, priority, phase,
linkBlocked, parent?}], "priorities": [...], "statuses": [...], "showCompleted", "expectShown":
[ids], "expectContext": [ids], "expectCounts": {priority:{}, status:{}} } ] }`. The values are proto
enum names (`PRIORITY_HIGH`, `PHASE_BLOCKED`) and status keys (`done`, `blocked`…). It is read by
`ui/src/lib/filter-rules.test.ts` (with `tree.ts` rows) and by
`android/.../today/FiltersTest.kt` (with `rows()`) through `MiniJson`, as `drops.json` is.

## API design
None. No proto, RPC or validation change. `AddTask.priority` stays; the mac UI only stops sending
the active level.

## Data model & migrations
None. The filters live in memory. Show completed keeps its persisted preference
(`dayplan.showCompleted`; Android's `showCompleted`).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Priority filter state (mac) | **Extend → replace** | `PriorityFilter` → `TaskFilters` | A second dimension and multi-select. Same App-owned pattern |
| Match rule (mac) | **New** pure module | `filter-rules.ts` | Pure helpers take a `blocked` callback, so they never import the store |
| Counts (mac) | **Extract/replace** | `filterCounts` replaces `priorityCounts` (removed) | One function, with each dimension applying the other. No dead code (ARCH-9) |
| Context rows (mac) | **Reuse** | `tree.ts` `rows()` `also`, plus `showDone` | Already generic for `/` and priority |
| Done rows under a Done filter (mac) | **Extend** | `TaskStore.rows(…, showDone)` → `RowOpts.showDone` | The store reads `showCompleted` itself (ARCH-6) |
| Link-blocked (mac) | **Reuse** | `TaskStore.blocked(id)` (`stores/tasks.svelte.ts:718`) as `Blocked` | Predicted. `Task.blocked` from the server isn't |
| Filter grace timers | **Reuse** | `Grace` (`start/cancel/clear/dispose/leaving`), today's `prioGrace` instance; Android: a new `filterKeep` flow modelled on `grace`/`startGrace` | Same timers. The filter keep is separate from the completion keep (learning: grace keeps) |
| Leaving rows, every route | **New**: match diff with a pending baseline. It replaces `cyclePriority`'s start and `prio.leaves` | `TaskFilters.track`; the VM leave collector | Per-action starts miss cascades, unblocking, links and sync. The view keeps `onhide` and the selection (ARCH-1). Pending rows keep the first frame (ARCH-2/3) |
| Completion grace | **Reuse** unchanged | `actions.ts` `grace`; VM `startGrace` | A different rule |
| Status check look | **Extract** | `StatusCheck.svelte` from StatusMenu's copy of TaskRow's check CSS | A third copy would come with StatusCounter. TaskRow's interactive check stays apart (Risks) |
| Priority counter | **Extend** | `PriorityCounter.svelte` (`active` becomes a set) | The look is unchanged |
| Android match | **New** | `Filters.kt` over `DayTask` | `RowUi` is post-filter and lazily cached, and can't count done tasks or collapsed subtasks (ARCH-4) |
| Android rows | **Extend** | `TodayRows.rows()` (parameters appended) | The one row builder for day and week |
| Android chips / sheet | **New** | `FilterSheet.kt` (`ModalBottomSheet`, material3 already a dependency); chips styled like `PriorityChoice` (`TaskControls.kt:223`), reusing `PriorityDot` and `StatusCheck` | No chip or sheet exists. The filter must sit over the list in place |
| TS ↔ Kotlin parity | **Reuse pattern** | `test/fixtures/filters.json` + `MiniJson` | One fixture drives both copies (learning: twin mechanisms) |
| Reveal clears filters | **Extend** | mac `TaskList.revealTask` (`:547-583`); Android `revealOnToday` (`TodayViewModel:554`) | Both already clear what hides the row |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| The core owns the rules; UIs are projections (tenet 13) | Filtering is a view projection on both apps. No stored value is computed by a client. Nothing feeds a write |
| ADR 0028/0039: Kotlin filters by display preferences and formats; no product rule in Kotlin | ADR 0047 **refines 0039 (and through it 0028)**. In-memory presentation filters and their per-option counts are computed in Kotlin from view fields, kept in step with TS by `filters.json`, and never written (ARCH-5) |
| Pure UI helpers never import the store | `filter-rules.ts` takes `Blocked` |
| State that outlives a view is an App-owned `.svelte.ts` class | `TaskFilters` |
| Svelte: state a render depends on is settled before the DOM update | `track` runs in `$effect.pre`, declared above its readers, and pending rows keep the first render |
| Android VM `state` is a pure combine; streams run only while collected (conventions:47, ADR 0028) | The leave step is an `onEach` before `stateIn`, so it runs only while subscribed. It writes `filterKeep` and `baseline`, which feed the combine as inputs, never from inside the lambda |
| Esc has three owners | TaskList rows, CalendarGrid rows and CommandBar `onclear` all call `filters.clear()` |
| No modal, no extra clicks (tenets 1, 3) | mac: one click, in place. Android: the sheet the user chose, non-blocking, applied live |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1, AC-2 | StatusCounter, TaskFilters, TaskList | e2e (`test/e2e/unified-filters.spec.ts`) + unit |
| AC-3 | `statusMatches` (both) | fixture + e2e + Android JVM acceptance |
| AC-4 | `filterMatches` / `matches` | fixture + e2e + JVM |
| AC-5 | TaskList (`/` AND filters) | e2e |
| AC-6 | CalendarGrid | e2e (week, month, "+N more") |
| AC-7 | `filterCounts` (both) | fixture + e2e + JVM |
| AC-8, AC-25 | `showDone` (`TaskStore.rows`, `TaskStore.forDay`, `tree.ts`), Kotlin rows | fixture + e2e (list, week, month) + JVM |
| AC-9 | rows | fixture + e2e + JVM |
| AC-10 | `TaskFilters.track` + `hideFiltered`; the VM leave step + `filterKeep` | unit (fake timers; **the same DOM node kept across the change**; undo cancels; a toggle with unchanged matches) + e2e (selection moves off; undo keeps the selection) + JVM (virtual time; a toggle on an unchanged view; a zero-count toggle then a change still gets grace) |
| AC-11 | add sites; the added set | e2e + JVM |
| AC-12 | the Esc owners | e2e |
| AC-13 | FilterStrip, digit keys | e2e |
| AC-14 | in memory on both; prefs unchanged | e2e (reload) + JVM (a new VM over the same prefs) |
| AC-15, AC-16 | FilterSheet, VM, rows | JVM acceptance + instrumented (`androidTest/.../today/FiltersTest.kt`) |
| AC-17 | FilterButton, FilterSummary, FilterSheet | instrumented |
| AC-18 | Clear, summary ✕ | instrumented + JVM |
| AC-19 | WeekAgenda, `DaySection.filtered` | JVM + instrumented |
| AC-20 | filter state across navigation | e2e + JVM |
| AC-21 | `tree.ts` context; `rows()` context | fixture + e2e + JVM |
| AC-22 | toggles, `PRIORITY_KEYS` | unit + e2e |
| AC-23 | "No matches." / "No matching tasks" | e2e + instrumented |
| AC-24 | `revealTask`, `revealOnToday` | e2e + instrumented (`RevealTest`) |

There are no Go acceptance tests, since nothing changes in the API.
`test/acceptance/unified-filters/README.md` lists every AC and where it is tested.

## Changes to existing tests (a rule change greps every test layer)
- **mac, inherit-priority removed:**
  - `test/e2e/priority-filter.spec.ts:314-349` and `:745-801` now assert no priority and that the
    task stays visible;
  - `test/e2e/list-inline-add.spec.ts:528-552` likewise.
- **mac, multi-select:**
  - `priority-filter.spec.ts:147-164` (`expectPressed` takes a set), `:316-345` and `:475-521`.
- **mac, the counter moves into the strip:**
  - helpers `test/e2e/calendar.ts:97-108`, whose names stay;
  - `priority-marker.spec.ts:710-713` (always shown);
  - `shortcut-help.spec.ts:366-391`.
- **mac unit:**
  - `priority-filter.test.ts` → `task-filters.test.ts`;
  - `priority.test.ts` loses the `priorityCounts` cases, which move to `filter-rules.test.ts`;
  - `actions.test.ts:76-78` and `:267-300`;
  - `PriorityCounter.test.ts`;
  - `tree.test.ts` and `stores/tasks.test.ts` (`showDone` on `rows` and `forDay`).
- **Android:**
  - `TodayRowsTest.kt` and `DetailsAcceptanceTest.kt:419,834` compile unchanged, since the
    parameters are appended;
  - `TodayViewModelTest.kt:99-106`;
  - instrumented `TodaySupport.kt:120-129,240` (`doneToggle` now goes through the sheet),
    `TestSupport.kt:229-231`, `TodayTest.ac4_showCompletedPersists` and `TodayScreenTest.kt:47`
    (`Ready(...)` defaults).
- **Docs:**
  - `docs/architecture.md:62-66` and its Android row;
  - `docs/design.md:23-29,105-111,249-251,274-275` and its Android section;
  - `website/docs/mac/filtering.md` and `website/docs/android/overview.md`;
  - the brain's abstractions (`:84`, `:100`) and architecture rows, at learn.

## Security considerations
None new: local presentation of data the app already holds, with no input parsing, storage, IPC or
network. The sheet takes only taps.

## Alternatives considered
### Filtering in the Go core (one implementation): rejected
It needs a filter parameter on the WatchDay/WatchDays views, which the spec rules out, and a round
trip on a toggle that must be instant. The fixture gives parity for a fraction of the cost.

### Per-action grace starts (extend `cyclePriority` to setStatus/setPhase): rejected
They miss rows that leave by cascade, unblocking, link edits and sync, all listed in the spec. They
also keep two diverging hide implementations.

### A post-render `$effect` / in-combine diff / a `viewModelScope` collector: rejected
- A post-render effect removes the leaving row, then rebuilds it, which can drop an in-place edit
  and its focus.
- An in-combine write feeds back into its own inputs.
- A collector in `viewModelScope` pins the `WhileSubscribed` upstream (WatchDay) forever.
- Pending rows plus a pre-render step (mac) or an `onEach` before `stateIn` (Android) keep the first
  frame right.

### Keep "N done" in the Android count line as well: rejected
The user asked to consolidate the Android filters, and two controls for one preference adds noise.

### A status popover on mac: rejected at the prototype
The user wants every value on screen, one click each.

## Risks & open points
- **mobile-search** (in flight, build phase) touches `TodayRows.kt`, `TodayScreen.kt` and
  `TodayViewModel.kt`, and claims ADR 0046.
  - The overlaps are small textual ones; whichever merges second reconciles.
  - A search reveal should clear hiding filters, as AC-24 does for reminders. If mobile-search
    lands first, this feature extends its reveal path.
- **TaskRow's interactive check CSS** stays apart from `StatusCheck`. Its "change both together"
  comment is updated to point at `StatusCheck`.
- **Match-diff cost:**
  - mac recomputes `matchedIds` over the view's tasks (≤ ~1,000) on each change; Android over the
    shown view.
  - Both are O(n) set builds, guarded by the existing `@perf` specs and `CorePerfTest`, with no new
    budget.
- **Android device tests:** moving "N done" into the sheet changes the shared `doneToggle` helper.
  Plan one full `android-test-device` run after that slice (learning: long device runs).
- **Grace:** 2 s on Android and 600 ms on mac, settled as each platform's completion grace.

## Proposed ADRs
- `docs/adr/0047-unified-task-filters.md` (Accepted). It **refines ADR 0039, and through it 0028**
  (status lines updated: "refined by 0047"). It records:
  - client-side, multi-select priority and status filters on both apps;
  - Done is a status value that overrides show completed;
  - in-memory presentation filters and per-option counts are computed in Kotlin from view fields,
    never written;
  - one rule, two implementations, kept in step by `test/fixtures/filters.json`;
  - rows leave the filters through a match diff with a pending baseline and the platform's
    completion grace.

  0046 is claimed by the unmerged mobile-search branch; on a collision the later merger renumbers.
