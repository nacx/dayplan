# Design: Filter tasks by priority
> **Revised 2026-12-06** after main moved to 5d6fa8e: priority-marker #41, subtasks #40,
> swipe #38, markdown-notes #39 and reminders #42 merged. What changed:
> - the list pipeline is now tree-based (`tree.rows` gains `also`);
> - AddTask uses field 7;
> - `store.add` takes `parent` before `priority`;
> - swipe peeks are filtered;
> - reminder reveal clears the filter (AC-18);
> - subtasks are in scope (AC-17);
> - the list `hide` is generic;
> - PriorityCounter's markup and citations are refreshed.
Spec: ./spec.md · Exemplar features: **show completed** (`h` + header toggle with `aria-pressed`,
App-owned view-wide state: `App.svelte:108,215-223`, bfa446f / 0253546) and the **`/` filter**
(App-owned `Filter`, applied in every view, survives navigation: `filter.svelte.ts`, 0253546 AC-27).
AC-16 follows **SetPriority** (priority-phase #26, `4a1676e`) for the enum field and the
today-list `AddTask` recipe. Chosen visual option: **1 · Pressed counter** (design-options.html v1,
user 2026-12-05).

## Overview
The filter is a UI projection, plus one small additive API change.

1. **PriorityFilter** (new, `ui/src/lib/priority-filter.svelte.ts`). App owns it next to `Filter`
   and `Grace`. It holds the active level (`Priority | null`) and a `matches(t, keep)` predicate.
   It is a separate class from `Filter` on purpose: the counts must follow `/` but not the priority
   filter (ARCH-5 in priority-marker's design). The views therefore apply the steps in a fixed order:
   `forDay` (show completed + grace), then `filter.matches` (text), then the counts, then
   `prio.matches` (priority).
2. **Re-prioritise grace.** App owns a second `Grace` instance, `prioGrace`. `rowActions.cyclePriority`
   starts it when the new priority leaves the active level, and cancels it when the priority matches
   again. `prio.matches` keeps ids in `prioGrace.leaving`, and a level change clears `prioGrace`. Reusing the completion `Grace` instance
   would be wrong: `setStatus` cancels it on every status change, and its `leaving` set dims rows as
   completed.
3. **Counter as control.** priority-marker's `PriorityCounter` gains a `none` level, an `active`
   prop and an `ontoggle` callback. Each level becomes a `button` with `aria-pressed`. Option 1's
   styling: the active level gets a `--surface-selected` pill, and the other levels fade to 0.4.
   `PriorityCounts` gains `none`.
4. **Keys.** `3`/`2`/`1`/`0` go in App's global keydown next to `h`. That handler runs in all three
   views and already skips text fields (`isTextField`). Esc on the rows clears both filters.
5. **Add with priority (AC-12/16).** `AddTaskRequest` gains `Priority priority = 7` with
   `enum.defined_only`: omitted or UNSPECIFIED means none, as today. `core.AddTask` gains
   `Priority`. The store's `add(...)` takes the priority and puts it on the optimistic task and in
   the request. Every add path passes `prio.level ?? Priority.UNSPECIFIED`. That gives one RPC and
   one undo step.

Tenets: in place, one key or click, no new chrome (the counter already exists), no loading state
(tenets 1, 3, 7, 9). The core gains only a creation-time attribute; filtering stays out of it, like
`/` (tenet 13).

## Diagrams

Placement. The changed and new components by layer. The arrows follow the allowed dependency
direction (UI → client → adapter → core → domain; store → core).
```mermaid
flowchart LR
  classDef new fill:#f2541b,stroke:#f2541b,color:#fff
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#eee,stroke:#999,color:#333
  subgraph UI["ui/ (Svelte)"]
    App["App.svelte · owns filter, prio, grace, prioGrace; digit keys; head"]:::changed
    PF["lib/priority-filter.svelte.ts · PriorityFilter"]:::new
    PC["PriorityCounter.svelte (from #32)"]:::changed
    PR["lib/priority.ts · PriorityCounts + none"]:::changed
    TL["TaskList.svelte"]:::changed
    CG["CalendarGrid.svelte"]:::changed
    ACT["lib/actions.ts · rowActions.cyclePriority"]:::changed
    GR["lib/grace.svelte.ts · Grace"]:::existing
    FI["lib/filter.svelte.ts · Filter"]:::existing
    ST["stores/tasks.svelte.ts · TaskStore.add(…, priority), rows(…, also)"]:::changed
    TR["lib/tree.ts · rows (RowOpts.also)"]:::changed
  end
  subgraph Contract["api/"]
    PROTO["AddTaskRequest.priority = 7"]:::changed
  end
  subgraph Adapter["internal/adapter/connectapi"]
    SRV["Server.AddTask → priorityFromProto"]:::changed
  end
  subgraph Core["internal/core"]
    CORE["AddTask.Priority · Service.AddTask"]:::changed
  end
  subgraph Domain["internal/domain"]
    DOM["Priority.Valid"]:::existing
  end
  App --> PF
  App --> PC
  App --> PR
  App --> GR
  PC -.ontoggle callback.-> App
  App --> TL
  App --> CG
  TL --> PF
  CG --> PF
  TL --> FI
  CG --> FI
  TL --> ACT
  CG --> ACT
  ACT --> GR
  ACT --> PF
  TL --> PR
  CG --> PR
  TL --> GR
  CG --> GR
  PC -.types.-> PR
  TL --> ST
  ST --> TR
  CG --> ST
  ST --> PROTO
  SRV --> PROTO
  SRV --> CORE
  CORE --> DOM
```
Legend: solid orange = new, dashed orange = changed, grey = existing and unchanged.

Types and functions: the contracts this feature adds or changes. There are no Go interfaces: the
`core.Planner` method set is unchanged, and only the `AddTask` command struct gains a field.
```mermaid
classDiagram
  class PriorityFilter {
    <<class>>
    +constructor(onchange?: () => void)
    +level: Priority | null
    +toggle(p: Priority) void
    +clear() void
    +matches(t: Task, keep: ReadonlySet~string~) boolean
    +leaves(t: Task) boolean
  }
  class PriorityCounts {
    <<type>>
    +number high
    +number medium
    +number low
    +number none
  }
  class PriorityCounter {
    <<component>>
    +counts: PriorityCounts
    +active: Priority | null
    +ontoggle(p: Priority) void
  }
  class RowActions {
    <<interface>>
    +cyclePriority(t: Task, dir: Direction) void
  }
  class TaskStore {
    +add(title, day?, after?, parent?, priority?) string
    +rows(day, keep, today, query, also?) Row[]
  }
  class AddTask {
    <<Go struct>>
    +Priority domain.Priority
  }
  class Grace {
    +leaving: ReadonlySet~string~
    +start(id, onhide?) void
    +cancel(id) void
    +clear() void
  }
  class App {
    <<component>>
    +prio: PriorityFilter
    +prioGrace: Grace
  }
  class TaskList_CalendarGrid {
    <<component>>
    +hidePrio(id) void
  }
  App --> PriorityFilter : creates (onchange = prioGrace.clear), toggle()
  App --> Grace : creates prioGrace
  PriorityCounter ..> App : ontoggle(p) callback
  PriorityCounter --> PriorityCounts : renders
  RowActions --> PriorityFilter : reads level
  RowActions --> Grace : prioGrace start/cancel
  TaskList_CalendarGrid --> PriorityFilter : matches(t, prioGrace.leaving)
  TaskList_CalendarGrid --> RowActions : creates with prio options
  TaskStore --> AddTask : AddTaskRequest.priority (via Connect)
```

Interaction 1, AC-1/AC-2/AC-8: selecting a level re-derives the views in the same frame. The counts
are taken before the priority predicate.
```mermaid
sequenceDiagram
  actor U as User
  participant A as App (keydown / head)
  participant PF as PriorityFilter
  participant TL as TaskList
  participant PC as PriorityCounter
  U->>A: press 3 (or click the high level)
  A->>PF: toggle(Priority.HIGH)
  PF-->>TL: level changes ($state)
  TL->>TL: priorities = priorityCounts(all.filter(filter.matches)) (top-level, text only)
  TL->>TL: rows = store.rows(day, grace.leaving, today, filter.query, prioHit)
  TL->>TL: tasks = rows.map(r => r.task) (context parents per the tree rule)
  TL-->>A: header(counts, priorities)
  A-->>PC: counts, active = HIGH
  PC-->>U: high pressed, others faded, list shows only high rows
  alt same level again (AC-3)
    U->>A: press 3
    A->>PF: toggle(HIGH) → level = null
    TL-->>U: every row again, nothing pressed
  end
```

Interaction 2, AC-11: re-prioritising a filtered row, and the failure path.
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList
  participant RA as rowActions
  participant S as TaskStore
  participant G as prioGrace (Grace)
  U->>TL: p on a selected high row (filter = HIGH)
  TL->>RA: cyclePriority(task, 1)
  RA->>S: setPriority(id, NONE) (optimistic)
  RA->>G: start(id, hidePrio) (NONE ≠ HIGH)
  TL-->>U: row stays (in G.leaving), new dot
  alt p again within the grace
    RA->>S: setPriority(id, LOW)
    RA->>G: start(id, hidePrio) (restarts the timer)
  else grace ends
    G->>TL: hidePrio(id): recompute rows with prioGrace.leaving minus id, move the selection if gone
    G->>G: leaving.delete(id) → the row hides
  end
  alt SetPriority fails
    S->>S: roll back to HIGH + quiet notice
    TL-->>U: the row matches again and stays
  end
  U->>TL: ⌘Z
  TL->>S: undo() → priority HIGH again
  TL-->>U: the row shows again (it matches)
```

Interaction 3, AC-12/AC-16: adding while filtered.
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList / CalendarGrid
  participant S as TaskStore
  participant API as Connect AddTask
  participant C as core.Service.AddTask
  U->>TL: n, types "Prep demo", Enter (filter = MEDIUM)
  TL->>S: add(title, day, after, prio.level ?? UNSPECIFIED)
  S->>S: optimistic Task{priority: MEDIUM}, intent {kind:add}
  TL-->>U: the row is shown at once (matches MEDIUM)
  S->>API: AddTaskRequest{…, priority: MEDIUM}
  API->>C: AddTask{Priority: domain.PriorityMedium}
  alt valid
    C->>C: Priority.Valid(), Task.Priority = Medium, apply(change(nil → t))
    C-->>S: task, revision (one undo step)
  else undefined enum (other clients)
    API-->>S: INVALID_ARGUMENT (protovalidate defined_only, and the core checks Valid())
    S->>S: roll back the optimistic add + quiet notice
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `lib/priority-filter.svelte.ts` | `ui/src/lib` | new | `PriorityFilter`: `level` state, `toggle`, `clear`, `matches(t, keep)`, `leaves(t)`. The grid's `hidePrio` uses `leaves`; the list doesn't (it recomputes rows). Pure apart from `$state`, with unit tests next to it. |
| `App.svelte` | `ui/src` | changed | Creates `prioGrace = new Grace()` (disposed like `grace`) and `prio = new PriorityFilter(() => prioGrace.clear())`, so a level change ends every re-prioritise grace (ARCH-4) and passes both to TaskList and CalendarGrid. Digit keys `3/2/1/0` sit in `keydown` next to `h`. The `head` snippet renders `PriorityCounter` with `active={prio.level}` and `ontoggle={(p) => prio.toggle(p)}`. |
| `PriorityCounter.svelte` (#32) | `ui/src/lib/components` | changed | Four levels (high, medium, low, none). Each level is a `button type=button` with `aria-pressed` and an `aria-label` like `Filter by high priority: 2 open tasks` (`no priority` for none, singular "task" for 1). The group is `role=group aria-label="Filter by priority"`. It renders when `total > 0 \|\| active !== null`. Option 1 CSS uses the App header-button idiom (`all: unset`, `--radius`, hover `--surface-hover`, focus-visible `inset 0 0 0 1px var(--focus)`); see Interfaces. |
| `lib/priority.ts` (#32) | `ui/src/lib` | changed | `PriorityCounts` gains `none`; `priorityCounts` counts open tasks without a priority into `none`. Adds `PRIORITY_KEYS: Record<string, Priority>` (`"3"→HIGH … "0"→UNSPECIFIED`). |
| `TaskList.svelte` | `ui/src/lib/components` | changed | *(Revised for main 5d6fa8e: the list renders `store.rows` (tree.ts), with subtasks and context rows.)* New props `prio` and `prioGrace`. `prioHit = (t) => prio.matches(t, prioGrace.leaving)`. The step order is as follows:<br>• `priorities = priorityCounts(all.filter(filter.matches))`: top-level tasks, text filter only. This is the same set as #32's "depth 0, not context" rows, but it ignores the priority filter (AC-8).<br>• `rows = store.rows(day, grace.leaving, today, filter.query, prioHit)`. Subtasks follow the `/` rule (AC-17).<br>• `tasks = rows.map(r => r.task)`.<br>• `hit = (t) => matches(t, filter.query) && prioHit(t)`. It is used by both `matching = tasks.filter(hit).length` and `firstMatch()` (`tasks.findIndex(hit)`), so ↓ or Enter from the bar never lands on a context parent (revision ARCH-3).<br>• `peekRows` passes the same `prioHit` (swipe previews).<br>The `empty` snippet shows "No matches." when `filter.filtering \|\| prio.level !== null` (live page and peek). Esc with no selection runs `filter.clear(); prio.clear()`. The add paths (`add(title, after?, parent?)` from CommandBar and `submitBelow`) pass `prio.level ?? Priority.UNSPECIFIED` as `store.add`'s 5th argument. `revealTask` clears the priority filter only when it would hide the task (revision ARCH-4): after it un-collapses the parent and handles `/`, it runs `if (!store.rows(day, grace.leaving, today, filter.query, prioHit).some(r => r.task.id === id)) prio.clear()`. So a non-matching subtask of a matching parent keeps the filter (AC-18). **Hide:** the existing `hide(id)` is already generic: it recomputes `store.rows` with `grace.leaving` minus `id` and moves the selection if the row is gone. It is split into a shared `moveOff(id, after)`, and the two callers differ only in which `keep` loses `id`:<br>• `hide`: `grace.leaving` minus `id`, with `prioHit` unchanged;<br>• `hidePrio`: `prioGrace.leaving` minus `id`, with `grace.leaving` unchanged.<br>This handles overlapping graces with no separate predicate (supersedes ARCH-3's `leaves` for the list). **`prioGrace.leaving` is never passed as a `store.rows`/`forDay` `keep`**: that `keep` un-hides done tasks and their `completedWithParent` blocks. Hints gain `3 2 1 0 priority`. |
| `CalendarGrid.svelte` | `ui/src/lib/components` | changed | *(Revised for main 5d6fa8e: swipe peeks.)* `cellsOf(days)` returns `{date, day, textRows, rows}`. `textRows = store.forDay(date, grace.leaving, today).filter(filter.matches)` and `rows = textRows.filter(prioHit)`. Every existing reader of `c.rows` therefore gets the priority-filtered rows: the cap and "+N more" (DayCell), the cell open count, echoes, `onScreen`, `dropTask`, flip keys and the **peek cells**. `periodUnique` is built from the live cells' `textRows` (ARCH-1). From that one map:<br>• `priorities = priorityCounts(periodUnique.values())`;<br>• `periodTasks` = the number of values passing `prioHit`.<br>The grids show top-level tasks only, as with `/`. Esc with no selection runs `filter.clear(); prio.clear()`. The add paths `add(title)` and `submitLine(day, title)` pass the level. `hidePrio(id)`: `if (t && prio.leaves(t)) leave(id)`, mirroring the grid's done-only `hide`, which is unchanged. Hints gain the digits. |
| `lib/tree.ts` | `ui/src/lib` | changed | `RowOpts.also`, an optional predicate ANDed with the query wherever `rows` tests a match. With no query and no `also`, rows are unchanged. `store.rows` passes it through. |
| `lib/actions.ts` | `ui/src/lib` | changed | `rowActions(store, grace, onhide, prio: { filter: PriorityFilter; grace: Grace; onhide: (id) => void })`. `prio` is **required** (ARCH-5), so no view can silently drop AC-11. `cyclePriority` computes `next` and calls `store.setPriority`. It then calls `prio.grace.start(id, prio.onhide)` only when the task **was shown as a match before the change** (`task.priority === filter.level \|\| prio.grace.leaving.has(id)`) and `filter.level !== null && next !== filter.level` (revision ARCH-1). Otherwise it calls `prio.grace.cancel(id)`. A context parent therefore never enters the grace: re-prioritising it doesn't promote it to a match and briefly show its non-matching subtasks (AC-17). |
| `lib/grace.svelte.ts` | `ui/src/lib` | changed | Adds `clear()`, which cancels every timer and empties `leaving` (ARCH-4). Unit-tested. |
| `stores/tasks.svelte.ts` | `ui/src/lib/stores` | changed | `add(title, day?, after?, parent?, priority = Priority.UNSPECIFIED)`, and `rows(day, keep, today, query, also?)` passes `also` to tree.rows. `add` sets `priority` on the optimistic task; `#call` "add" sends `priority: op.task.priority`. |
| `api/dayplan/v1/planner.proto` | api | changed | `AddTaskRequest.priority = 7` (6 is `parent_task_id`, added by subtasks) (see API design). Regenerated code is committed (`make gen`). |
| `internal/core` (`core.go`, `planner.go`) | core | changed | `AddTask.Priority domain.Priority`. `Service.AddTask` checks `cmd.Priority.Valid()` → `ErrInvalid`, next to the other stateless checks, and sets `Task.Priority`. |
| `internal/adapter/connectapi/server.go` | adapter | changed | `Server.AddTask` maps `priorityFromProto(req.Msg.GetPriority())`, and an error goes through `toConnectError`. |
| `docs/design.md` | docs | changed | Global key table: `3 2 1 0` filter by priority. Rows and grid table: Esc clears both filters. The header line mentions the counter as a filter. |
| `test/acceptance/priority-filter/` | tests | new | `README.md` (AC-1…AC-16 with their test level). AC-16 tests use `harness.NewClient`. |
| `test/e2e/priority-filter.spec.ts` | tests | new | AC-1…AC-15. |

## Interfaces & contracts
```ts
// ui/src/lib/priority-filter.svelte.ts (new)
import { Priority, type Task } from "../gen/dayplan/v1/planner_pb";

/**
 * The priority filter (spec priority-filter): at most one level at a time. App owns one, so it
 * persists across views and navigation, like Filter. It applies after the counts.
 */
export class PriorityFilter {
  /** `onchange` runs after every level change (App passes `() => prioGrace.clear()`). */
  constructor(onchange?: () => void);
  /** The active level; Priority.UNSPECIFIED filters tasks without a priority; null is off. */
  get level(): Priority | null; // backed by $state; set only through toggle/clear
  /** Makes `p` the active level, or clears it when it already is; then onchange. */
  toggle(p: Priority): void;
  /** Turns the filter off (onchange only if it was on). */
  clear(): void;
  /** Whether a level is active and `t`'s priority differs from it (hidePrio's predicate). */
  leaves(t: Task): boolean;
  /**
   * Whether `t` is shown: no level, its priority equals the level, or it is in `keep` (its
   * re-prioritise grace). An arrow, so it can be passed around.
   */
  matches: (t: Task, keep: ReadonlySet<string>) => boolean;
}
```

```ts
// ui/src/lib/priority.ts (extends #32)
export type PriorityCounts = { high: number; medium: number; low: number; none: number };
/** Open tasks per level, `none` for tasks without a priority. Pass each task once. */
export function priorityCounts(tasks: Iterable<Task>): PriorityCounts;
/** The digit keys that select a level (spec AC-2): 3 high, 2 medium, 1 low, 0 none. */
export const PRIORITY_KEYS: Readonly<Record<string, Priority>>;
```

```svelte
<!-- PriorityCounter.svelte (from #32, now interactive) -->
<script lang="ts">
  let { counts, active, ontoggle }: {
    counts: PriorityCounts;
    active: Priority | null;
    ontoggle: (p: Priority) => void;
  } = $props();
</script>
<!--
  Renders when the total (none included) > 0 or active !== null:
  <span class="priorities" class:active={active !== null} role="group" aria-label="Filter by priority">
    <button type="button" class="level" data-priority="high" aria-pressed={active === HIGH}
      aria-label="Filter by high priority: 2 open tasks" title="High priority (3)"
      onclick={() => ontoggle(HIGH)}><svg viewBox="0 0 8 8"><circle …/></svg>2</button>
    … medium (2), low (1), none (0): `data-priority="none"`, its circle unfilled with a --text-faint
    stroke (the rows' empty ring). It keeps #32's SVG dot (r 3.5 in 8×8); a `span role=img` becomes
    a `button` (the button's aria-label replaces the img's).
  </span>
  CSS (option 1):
  - .level: all: unset; padding 2px 5px; radius --radius; transitions on background, color and
    opacity (--motion-fast).
  - :hover background --surface-hover; :focus-visible box-shadow inset 0 0 0 1px var(--focus).
  - .active .level: opacity .4 (hover .8).
  - .level[aria-pressed=true]: opacity 1; background --surface-selected; color --text; weight 600.
  The group pulls back by its padding (margin-left -5px), so its first dot stays where #32 put it.
-->
```

```ts
// ui/src/lib/tree.ts (extend, revised 2026-12-06): an extra predicate ANDed with the query.
export type RowOpts = {
  showCompleted: boolean;
  keep: ReadonlySet<string>;
  query: string;
  /** Another filter a row must also pass (the priority filter); absent = none. */
  also?: (t: Task) => boolean;
};
// rows(): `hit(t) = matches(t, o.query) && (o.also?.(t) ?? true)` replaces `matches(t, o.query)` in
// both places (parent match, matching children). Existing callers are unchanged (no `also`).
// ui/src/lib/stores/tasks.svelte.ts
rows(day: PbDate, keep: ReadonlySet<string>, today: PbDate, query: string, also?: (t: Task) => boolean): Row[];
```

```ts
// ui/src/lib/actions.ts
export function rowActions(
  store: TaskStore,
  grace: Grace,
  onhide: (id: string) => void,
  prio: { filter: PriorityFilter; grace: Grace; onhide: (id: string) => void },
): RowActions;
// ui/src/lib/grace.svelte.ts
clear(): void; // cancels every grace period: timers cleared, `leaving` emptied, no onhide
// ui/src/lib/stores/tasks.svelte.ts
add(title: string, day?: Date, after?: string, parent?: string, priority?: Priority): string;
// priority goes on the optimistic Task (so #expected predicts it) and in #call "add" as `priority`.
```

```go
// internal/core/core.go
type AddTask struct {
	// … existing fields …
	// Priority is the new task's priority; the zero value is no priority. An undefined value is
	// ErrInvalid.
	Priority domain.Priority
}
```

**View props.** TaskList and CalendarGrid gain `prio: PriorityFilter` and `prioGrace: Grace`. The
header snippet types are #32's, with `PriorityCounts` now including `none`.

**DOM contract for tests:**
- Levels are `getByRole("button", { name: /^Filter by high priority/ })`. Use `exact`-safe names:
  no existing control contains "Filter by".
- The pressed state is `aria-pressed`.
- The rows keep `getByRole("option")`.

## API design
```proto
// AddTaskRequest creates a task.
message AddTaskRequest {
  // … fields 1-6 unchanged (6 = parent_task_id, subtasks #40) …
  // Optional priority of the new task. Omitted or PRIORITY_UNSPECIFIED means no priority (as
  // before this field existed); an undefined value is INVALID_ARGUMENT.
  Priority priority = 7 [(buf.validate.field).enum.defined_only = true];
}
```
| RPC | HTTP | New errors | Permission |
|-----|------|------------|------------|
| AddTask | `POST /v1/tasks` (unchanged, `body: "*"`) | INVALID_ARGUMENT for an undefined `priority` | none (local app) |

- **No presence: a deliberate exception** to conventions → "Enum request fields" (API-1). That
  rule (`optional` + `required` + `defined_only`) protects set/update requests, where an omitted
  zero would silently reset a value. On a create request, omitted equals the documented default
  (no priority), so nothing is reset. Requiring the field would reject every existing caller that
  doesn't send it: the UI store, `harness.Add`, e2e `seedTask`. That break is invisible to
  `buf breaking`. So it is a plain field with `defined_only`. The scoping of the convention is in
  the learnings inbox.
- **Compatibility.** The field is additive, so `buf breaking` is expected clean. Old clients don't
  send it, so they keep today's behaviour.
- **Validation.** It is checked twice: protovalidate `defined_only` at the adapter, and
  `Priority.Valid()` in the core (conventions → two layers).
- **Docs.** The doc comment is present, which satisfies buf lint COMMENTS.

## Data model & migrations
None. `tasks.priority` already exists, and the store's insert writes every column (`store.go:109,188`).

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| View-wide filter state, App-owned, survives navigation | reuse pattern / new class | `PriorityFilter` beside `Filter` (`filter.svelte.ts`) | Same shape and ownership as `Filter`. It is kept separate so the counts can sit between the text and priority steps, and so the bar's `filtering`/`open`/`clear` semantics stay text-only. |
| Keep a row visible for ~600 ms, then hide | reuse | `Grace` (`grace.svelte.ts`), second instance `prioGrace` | Exactly the mechanism (timers, `leaving` set, `onhide`, `--grace` token). A shared instance would be cancelled by `setStatus` and would dim rows. |
| The counter | extend | #32 `PriorityCounter`, `priorityCounts`, `PriorityCounts` | One counter, now interactive. This is the agreed ownership split (settled). |
| Header toggle look and behaviour | reuse | App header-button idiom (`App.svelte:343-356`) and `aria-pressed` (show completed) | Consistent hover, focus and pressed semantics. |
| Global single-key toggle | reuse | App `keydown` + `isTextField` (`App.svelte:101-118`, `keys.ts`) | `h` is the precedent. |
| Priority enum on a request, validation | reuse | `priorityFromProto` (`convert.go:82`), `Priority.Valid()` | The same as SetPriority. |
| Subtask-aware filtering | extend | `tree.rows` `RowOpts.also` + `store.rows(…, also)` (revised) | The `/` rule (context parents, matching children, collapsed) already exists. Adding a second predicate to it gives the priority filter the same semantics (AC-17), with no copied tree logic. |
| Optimistic add | extend | `TaskStore.add` + `#call` "add" | One more field on the predicted task and the request, so the undo mirror needs no change: `add`'s inverse is a delete. |
| onhide selection move | extend | TaskList `hide` (already generic) / CalendarGrid `hide` (done-only, unchanged) | List: `hide` and `hidePrio` share a `moveOff`, and each recomputes `store.rows` with only its own grace's `keep` minus the id. Grid: the done-only `hide` is unchanged, and a `leaves`-based `hidePrio` is added. |

There is no **Extract**: no logic is copied.

## Architecture compliance
| Rule (from architecture.md) | How this design honors it |
|-----------------------------|---------------------------|
| The UI reaches the core only through the generated client | The only new call data is `AddTaskRequest.priority`, sent through `createPlannerClient`. |
| Headless core owns behaviour (tenet 13) | The filter is a presentation projection, like `/`. The core gains a creation-time attribute that any client can use. Validation lives in the core. |
| Intent RPCs, two-layer validation, doc comments | AddTask stays the intent. protovalidate + `Valid()` in the core. Every addition is documented. |
| depguard layer rules | Changes stay inside their layers (proto, adapter → core → domain). No new imports across rules. |
| Plain types at boundaries | `core.AddTask` uses `domain.Priority`. The adapter converts it. |
| Generated code untouched by hand | `make gen`, committed. |
| ADR 0020 (App owns one `Grace` and one `Filter`, so view-wide state survives view switches) | Its intent is kept. App also owns `PriorityFilter` and a second `Grace` (`prioGrace`), for the same reason. The docs slice updates the App ownership sentence in docs/architecture.md, and the learn phase updates abstractions.md (`Grace`/`Filter`, `PriorityCounter`). |
| Tokens only, light and dark | `--surface-selected`, `--surface-hover`, `--focus`, `--text`, `--text-faint`, `--priority-*`. |

## AC → component map
| AC | Components | Test level |
|----|------------|------------|
| AC-1 click filters the list | PriorityCounter, PriorityFilter, TaskList | e2e + unit (PriorityFilter.matches, PriorityCounter click → ontoggle, aria-pressed) |
| AC-2 digit keys | App keydown, PRIORITY_KEYS | e2e |
| AC-3 toggle off | PriorityFilter.toggle | unit + e2e |
| AC-4 "none" level | priorityCounts, PriorityCounter | unit (counts table incl. none) + e2e |
| AC-5 week and month, "+N more" | CalendarGrid | e2e |
| AC-6 persists across navigation | App-owned PriorityFilter | e2e |
| AC-7 combines with `/` | TaskList order of steps | e2e |
| AC-8 counts ignore the priority filter | TaskList / CalendarGrid ordering | e2e |
| AC-9 counter stays while active, "No matches." | PriorityCounter render condition, TaskList | unit + e2e |
| AC-10 done tasks with show completed | forDay + prio.matches | e2e |
| AC-11 re-prioritise grace, undo | rowActions.cyclePriority, prioGrace, hidePrio, PriorityFilter.leaves, Grace.clear on a level change | unit (actions.test.ts and grace.test.ts with fake timers, priority-filter.test.ts; includes `p` on a context parent → no grace, its non-matching subtasks stay hidden) + e2e (`page.clock.runFor`) |
| AC-12 add while filtered, one undo | TaskStore.add, add paths | unit (store sends priority) + e2e |
| AC-13 Esc clears both | TaskList / CalendarGrid Esc | e2e |
| AC-14 digits not while typing | App keydown isTextField | e2e |
| AC-15 accessible buttons | PriorityCounter | unit (roles, names, aria-pressed) + e2e (Tab + Space) |
| AC-17 subtasks follow the `/` rule | tree.rows `also`, TaskList | unit (tree.test.ts table: context parent, matching parent with children, collapsed, both filters) + e2e |
| AC-18 reminder reveal clears the priority filter | TaskList revealTask | e2e (reminders fixture) |
| AC-16 AddTask priority (API) | proto, connectapi, core | acceptance (`test/acceptance/priority-filter/`: with priority, omitted, undefined → INVALID_ARGUMENT, undo removes in one step) + core unit (table) |

## Security considerations
There is no new trust boundary. The one new input is the AddTask priority, a closed enum validated
in two layers (protovalidate `defined_only`, core `Valid()`). The store's existing range check on
read (`store.go:273`) stays. The filter is local UI state and is never persisted or sent.

## Alternatives considered
### Visual options 2 (Segmented filter) and 3 (Counter + bar token) — not chosen
The user compared all three in the interactive prototype and picked option 1. Option 2 added
always-on chrome and changed #32's chosen look. Option 3 showed the state in two places and widened
the change into CommandBar.
### Priority level as a second field inside `Filter` — rejected
`Filter.matches` would hide the other levels before the counts are taken, so every other count would
read 0 (ARCH-5), unless every caller split it again. `Filter`'s `filtering`/`open`/`clear` drive the
bar's text mode, which the priority filter must not touch (CommandBar is unchanged in option 1).
### Reuse the completion `Grace` instance — rejected
`setStatus` cancels a grace on every status change. `leaving` is the `keep` of `forDay`/`store.rows`, which un-hides done tasks and their `completedWithParent` blocks. `leaving` also dims rows as completed.
### AddTask then SetPriority from the UI — rejected (user, design)
Two RPCs and two undo steps. The first ⌘Z clears the priority, so the task drops out of the
filter.
### Make the filter a core query — rejected
`/` is UI-only, and the counts depend on the view's loaded cells. Moving it into the core would be a
layer leak with no second consumer (the same reasoning as #32's counter).

## Risks & open points
- **#32, subtasks, swipe, markdown-notes and reminders are merged** (main 5d6fa8e), and the branch
  is synced onto them. The design is revised against that code.
- **#32 behaviour changed here:**
  - AC-13 (not interactive) is superseded by AC-15.
  - AC-12 (hidden when all 0): the counter now also stays while a filter is active (AC-9). With
    the new `none` level, a view whose open tasks all lack a priority now **shows** the counter
    (none N), where #32 hid it.
  - #32's accessible names change to `Filter by …`.

  #32's e2e tests for these get updated in the same slice, with a comment pointing at
  priority-filter.
- **Existing tests touched on purpose:**
  - `command.spec.ts:34-35`, `:64` and `:97-116` (Esc).
  - `priority-marker.spec.ts:685` (AC-12 hiding), `:720` (AC-13 quiet), `:181` and `:189-191` (name helper).
  - `calendar-views.spec.ts:936` and `:992-1008` (grid filter, AC-27 counts). The `matches` count now
    reflects both filters (from the one `periodUnique` map, ARCH-1); with no priority filter it is
    unchanged.
  - `keyboard.spec.ts:58` (key table) and `priority.spec.ts:194` (footer hints).
- **Overlapping graces.** A row re-prioritised and then completed within 600 ms sits in both
  `Grace` instances. The list's two hides each recompute rows with only their own grace's `keep`
  minus the id. The grid's predicates (`isDone`, `leaves`) each judge only their own cause. Either
  way, the selection moves when the row disappears.
- **Two Escs.** With a row selected, Esc deselects first, then clears both filters. That is the
  existing `/` behaviour.
- **Digits are global.** They work from anywhere outside a text field, header buttons included,
  as `h` does. The spec says "focus on the rows"; App-global is a superset with no conflict, since
  no other control uses digits.
- **Perf.** One more `filter` pass per cell is O(rows). The calendar perf specs stay in budget,
  and `Reveal` still caps the mounts.
- **Parallel branches:** none in flight touch these files as of 5d6fa8e. Scheduling may still
  touch TaskRow, but this feature doesn't.

## Proposed ADRs
None. The design adds a UI projection in the existing pattern and an additive request field. No
architectural rule or new pattern changes.
