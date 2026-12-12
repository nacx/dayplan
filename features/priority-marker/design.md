# Design: Align the priority marker in every view
Spec: ./spec.md · Exemplar feature: priority-phase (#26, `4a1676e`, the dot itself) for the row; the
list header's "N open · M in progress" counts (`TaskList.svelte:107-108` → `App.svelte:207-213`) for
the counter. Chosen visual option: **1 · Leading dot**, with the empty ring always visible
(design-options.html v2, user 2026-12-05).

## Overview
This is a UI-only change, with no API, core or store change. Priority is already on every `Task` the
UI holds.

1. **TaskRow.** The priority dot moves from after the title to right after the checkbox. That is a
   fixed column, because the checkbox is fixed-width and the dot comes before the title. It is
   rendered in every row: full and compact, and selected or not. A task without a priority always
   shows a faint empty ring there instead of the hidden `quiet` ring. While the title is being
   edited, an inert spacer of the same size holds the slot, so the title never jumps.
2. **Counter.** A new pure helper, `priorityCounts(tasks)` in `lib/priority.ts`, counts the open
   low, medium and high tasks in an iterable. A new display-only `PriorityCounter.svelte` renders
   the counts as dots with numbers.
   - **List view.** TaskList passes the counts of its filtered `tasks` to the header snippet.
   - **Week and month views.** CalendarGrid passes the counts of its period's unique tasks. It
     extends the existing `periodTasks` dedupe into a shared `periodUnique` map, so the dedupe isn't
     copied.
   - **Header.** App's `head` snippet renders the counter after the open count (list view) or after
     the day nav, `nav.days` (week and month views).

The design follows tenets 1, 3 and 13. Metadata stays small quiet glyphs, there's no new chrome or
loading state, and the counter is a pure projection of the tasks the view already shows, like the
existing header counts.

## Diagrams

Placement: the UI components this feature changes, inside the UI layer. Nothing below the client
changes.
```mermaid
flowchart LR
  classDef new fill:#f2541b,stroke:#f2541b,color:#fff
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#eee,stroke:#999,color:#333
  subgraph UI["ui/ (Svelte)"]
    App["App.svelte · head snippet"]:::changed
    TL["TaskList.svelte"]:::changed
    CG["CalendarGrid.svelte"]:::changed
    DC["DayCell.svelte"]:::existing
    TR["TaskRow.svelte"]:::changed
    PC["PriorityCounter.svelte"]:::new
    PR["lib/priority.ts · priorityCounts"]:::changed
    ST["TaskStore.forDay / isDone"]:::existing
    FI["Filter.matches"]:::existing
    TK["styles/tokens.css · --priority-*"]:::existing
  end
  subgraph Core["Go core (unchanged)"]
    API["Connect API"]:::existing
  end
  App --> TL
  App --> CG
  App --> PC
  TL --> TR
  CG --> DC --> TR
  TL --> PR
  CG --> PR
  PC -.types.-> PR
  App -.types.-> PR
  PH["lib/phase.ts · isDone"]:::new
  PR --> PH
  ST --> PH
  TL --> ST
  CG --> ST
  TL --> FI
  CG --> FI
  TR --> TK
  PC --> TK
  ST --> API
```
Legend: solid orange = new, dashed orange = changed, grey = existing and unchanged.

Types and functions: the contracts this feature adds or changes, and who uses them. No interfaces
(nothing crosses a layer boundary).
```mermaid
classDiagram
  class PriorityCounts {
    <<type>>
    +number high
    +number medium
    +number low
  }
  class priority_ts {
    <<module>>
    +priorityCounts(tasks: Iterable~Task~) PriorityCounts
    +priorityLabel(p: Priority) string
    +nextPriority(p: Priority, dir: Direction) Priority
  }
  class PriorityCounter {
    <<component>>
    +counts: PriorityCounts
  }
  class TaskListHeader {
    <<snippet>>
    Snippet~[counts: open,doing; priorities: PriorityCounts]~
  }
  class CalendarGridHeader {
    <<snippet>>
    Snippet~[priorities: PriorityCounts]~
  }
  priority_ts --> PriorityCounts : returns
  PriorityCounter --> PriorityCounts : renders
  TaskListHeader --> PriorityCounts : passes
  CalendarGridHeader --> PriorityCounts : passes
```

Interaction: the counter updates in place after `p` on the list (AC-11), and on the filter path
(AC-10). There's no failure path of its own: a failed priority write rolls back in the store, which
re-derives the counts (the alt branch).
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList
  participant A as rowActions
  participant S as TaskStore
  participant H as App head + PriorityCounter
  U->>TL: p (row selected)
  TL->>A: cyclePriority(task, 1)
  A->>S: setPriority(id, next) (optimistic)
  S-->>TL: forDay(...) re-derives
  TL->>TL: tasks = all.filter(filter.matches), priorities = priorityCounts(tasks)
  TL-->>H: header(counts, priorities)
  H-->>U: counts updated, same frame
  alt write fails
    S->>S: roll back + notice
    S-->>TL: forDay(...) re-derives
    TL-->>H: header(counts, priorities)
    H-->>U: counts back to the previous values
  end
  U->>TL: / "deploy"
  TL->>TL: tasks filtered → priorities recomputed
  TL-->>H: header(counts, priorities)
```

Row layout before and after (full row; a compact row keeps the same order, minus the glyphs after
the title until it's selected):
```mermaid
flowchart LR
  subgraph Before
    b1[check] --> b2[title] --> b3[dot] --> b4[tag / carried / link / notes] --> b5[⋯ disclosure · delete]
  end
  subgraph After
    a1[check] --> a3["dot or empty ring (spacer while editing)"] --> a2[title] --> a4[tag / carried / link / notes] --> a5[⋯ disclosure · delete]
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `TaskRow.svelte` | `ui/src/lib/components` | changed | Renders the dot right after `.check`, on every row (full and compact). The empty ring is always visible. While editing, a `span.glyph.slot` spacer holds the slot. The notes box indent includes the dot's slot. |
| `lib/priority.ts` | `ui/src/lib` | changed | Adds `PriorityCounts` and `priorityCounts()`. |
| `PriorityCounter.svelte` | `ui/src/lib/components` | new | Display-only counter: three dots with numbers, always all three levels. Renders nothing when the total is 0. Has accessible names, isn't focusable, has no handlers. |
| `TaskList.svelte` | `ui/src/lib/components` | changed | `priorities = $derived(priorityCounts(tasks))` (filtered). The header snippet type gains the second argument. |
| `CalendarGrid.svelte` | `ui/src/lib/components` | changed | `periodUnique` (a Map of id → Task over `cells[].rows`, which are filtered and uncapped). `periodTasks = periodUnique.size` and `priorities = priorityCounts(periodUnique.values())`. The header snippet takes `PriorityCounts`. |
| `App.svelte` | `ui/src` | changed | `head(counts, priorities)` renders `<PriorityCounter counts={priorities} />` as the header item right after `nav.days` (after ‹ label ›, and Today when it shows) in the grids, and right after `.count` in the list view, as in design-options.html. |
| `lib/phase.ts` | `ui/src/lib` | new (extract) | Pure `isDone` / `isDoing`, moved out of the store module so pure helpers needn't import the store (ARCH-1). The store re-exports them, and `order.ts` drops its private copy. |
| `DayCell.svelte` | `ui/src/lib/components` | unchanged | Already renders `TaskRow compact`. Its month CSS override (`.month :global(.row.compact)`, padding and line-height) isn't touched. |

## Interfaces & contracts
```ts
// ui/src/lib/priority.ts
import { Priority, type Task } from "../gen/dayplan/v1/planner_pb";
import { isDone } from "./phase";

/** Open tasks per priority level; "none" is not counted. */
export type PriorityCounts = { high: number; medium: number; low: number };

/**
 * Counts the open tasks (not done; in progress counts as open) of each priority in `tasks`.
 * The caller passes each task once (dedupe echoes before calling).
 * Tasks without a priority, and done tasks, are skipped.
 */
export function priorityCounts(tasks: Iterable<Task>): PriorityCounts;
```

```ts
// ui/src/lib/phase.ts (new, pure; extracted, ARCH-1)
import { Phase, type Task } from "../gen/dayplan/v1/planner_pb";
export function isDone(t: Task): boolean;   // t.phase === Phase.DONE
export function isDoing(t: Task): boolean;  // t.phase === Phase.DOING
// stores/tasks.svelte.ts keeps `export { isDone, isDoing } from "../phase"` so no caller changes;
// order.ts:168's private copy uses lib/phase.ts instead.
```

```svelte
<!-- ui/src/lib/components/PriorityCounter.svelte -->
<script lang="ts">
  import type { PriorityCounts } from "../priority";
  let { counts }: { counts: PriorityCounts } = $props();
</script>
<!--
  Renders nothing when high + medium + low is 0. Otherwise:
  <span class="priorities" role="group" aria-label="Open tasks by priority">
    <span class="level" data-priority="high" aria-label="2 high priority open tasks" title="…"><i></i>2</span>
    … medium, low (always all three, a 0 shown as 0)
  </span>
  The singular is "1 high priority open task". The dot colours are var(--priority-high|med|low).
  No tabindex and no handlers. The numbers use tabular-nums, --text-sm and --text-muted, like `.count`.
-->
```

Snippet signatures, the contract between the views and App:
```ts
// TaskList.svelte props
header: Snippet<[{ open: number; doing: number }, PriorityCounts]>;
// CalendarGrid.svelte props
header: Snippet<[PriorityCounts]>;
// App.svelte
{#snippet head(counts: { open: number; doing: number } | null, priorities: PriorityCounts)}
```

The TaskRow DOM contract, which tests rely on:
- **Order inside `.line`:** `button.check` → the priority element → `.title` → … (the rest unchanged).
- **Priority button:**
  - When not editing, it is always `button.glyph.priority[data-priority=none|low|medium|high]`, in every row (compact unselected included).
  - Its `aria-label` and `title` stay `Priority: <level>`, and `tabindex="-1"`.
  - Class `empty` replaces `quiet` when the level is none: always visible (opacity 1), drawn as a `--text-faint` stroked ring with no fill.
- **While editing:** `span.glyph.slot[aria-hidden=true]` replaces the button. It has the same outer box (14 px glyph, plus the 3 px padding and −3 px margin) and is `flex: none`, so `input.title`'s `flex: 1` can't squeeze it (ARCH-2). There is no priority button while editing, so `priority.spec.ts:68` still holds.
- **Unchanged:** a done task's filled dot keeps `opacity: .5`, the hit area (3px padding, −3px margin, `--surface-hover`) is the same, and click calls `stopPropagation` then `onpriority()`.
- **Notes box indent:** `.notes` `padding-left` becomes `calc(17px + var(--glyph) + 2 * var(--space-3))`, so notes stay aligned with the title.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|------------|--------|------------------------|---------------|
| Dot rendering, colours, click and keys | reuse | TaskRow priority button, `rowActions.cyclePriority`, `--priority-*` tokens | Only its position and empty state change. |
| Open/done test | **extract** | `isDone`/`isDoing` → `lib/phase.ts` (from `stores/tasks.svelte.ts:1084-1091`, plus `order.ts:168`'s copy) | Pure helpers in lib/ never import the store, which imports them (`order.ts:167`), so a store import would risk a cycle. The extraction is tiny (two one-liners, a re-export, one copy removed) and gets its own commit in the contracts slice. |
| Visible tasks of a view, after the filter | reuse | `TaskList.tasks`, `CalendarGrid.cells[].rows` | Already filtered. The grid rows are uncapped, so tasks behind "+N more" are included. |
| Period dedupe of echoes | extend | `CalendarGrid.periodTasks` → `periodUnique` map | `periodTasks` already dedupes by id. Keeping the Task objects lets both the size and the counts read it, so the dedupe isn't copied. |
| Counting per priority | new | `priorityCounts` in `lib/priority.ts` | Nothing counts by priority today. It's a pure function next to the other priority helpers, used by both views (two callers, so it isn't speculative). |
| Counter display | new | `PriorityCounter.svelte` | No existing component fits. Kept separate so #30 (priority-filter) can build on it. The counts are taken after the text (`/`) filter only. #30 must apply its priority predicate after the counts are derived (or keep it out of `Filter.matches`), or every other level would read 0 (ARCH-5). |
| Header slot | extend | App `head` snippet + view `header` snippet props | The existing path for header data (snippet arguments). |

One small **Extract**: `lib/phase.ts`.

## Architecture compliance
| Rule (from architecture.md) | How this design honors it |
|-----------------------------|---------------------------|
| UI reaches the core only through the generated client | No new calls: counts are derived from the store's loaded tasks. |
| Headless core owns behaviour (tenet 13) | The counter is a presentation projection of the tasks a view shows, like "N open". It depends on the UI-only `/` filter and the view's cells, which the core doesn't know. No business rule moves into the UI. |
| Plain types at every boundary; interfaces only at plausible seams | A plain TS type and function, with no interface. |
| Generated code untouched | Yes. |
| Tokens in light and dark (docs/design.md) | Only the existing `--priority-*`, `--text-faint` and `--text-muted` tokens are used. |

## AC → component map
| AC | Components | Test level |
|----|------------|------------|
| AC-1 dots align in the list | TaskRow | e2e (`priority-marker.spec.ts`: bounding-box centres) |
| AC-2 week alignment, wide and compact, selected or not | TaskRow, DayCell | e2e |
| AC-3 month alignment | TaskRow, DayCell | e2e |
| AC-4 titles line up | TaskRow | e2e (title boxes' left edges) |
| AC-5 empty ring always shown | TaskRow | e2e (computed opacity ≠ 0, not hovered; full and compact) + unit (TaskRow.test.ts: compact none renders the button with `empty`) |
| AC-6 dot behaviour unchanged | TaskRow, rowActions | e2e (the existing priority.spec.ts flows still pass, plus a compact-row click) |
| AC-7 no jump while editing | TaskRow | e2e (title's x before and after Enter) + unit (spacer rendered) |
| AC-8 counts open tasks of the list | priorityCounts, TaskList, PriorityCounter | unit (table) + e2e |
| AC-9 period counted once, "+N more" included | CalendarGrid periodUnique, priorityCounts | e2e (echo plus cap) |
| AC-10 follows the filter | TaskList / CalendarGrid | e2e |
| AC-11 updates in place, undo | TaskList, store | e2e (p, complete, add, delete, ⌘Z; no reload; `setDelay` shows no wait) |
| AC-12 hidden at 0, zeros shown | PriorityCounter | unit (component) + e2e |
| AC-13 quiet and accessible, colours | PriorityCounter | unit (names, no tabindex) + e2e (click does nothing, not focusable via Tab, computed colours equal the dot fills in light and dark via `emulateMedia`) |

No API change means no acceptance tests. `test/acceptance/priority-marker/README.md` lists the 13 ACs
and points each one at its e2e or unit test, per the convention (as calendar-views did).

## Security considerations
None: no new input, network, storage or trust boundary. The counter renders numbers only.

## Alternatives considered
### Option 2 · Trailing column, and option 3 · Gutter stripe — not chosen
The user compared all three in the interactive prototype and picked option 1. Trailing kept titles
still but left long gaps before the dot in the wide list. The stripe changed the glyph shape and
made the click target smaller.
### Keep the empty ring hidden until hover (spec as first written) — superseded
The user wants the empty ring visible, so unprioritised rows read as "no priority yet" and the column
stays continuous. AC-5 was revised accordingly.
### Hide the dot while editing with `visibility: hidden` instead of a spacer — rejected
Equivalent visually, but a hidden button stays in the DOM. A separate inert `span` keeps the existing
"no priority button while editing" behaviour and test, with no accessibility-tree ambiguity.
### Counter computed in the core (like the Dock badge's `PendingCount`) — rejected
It depends on the UI's `/` filter and the view's visible cells, which the core doesn't know. Moving
those to the core would be a layer leak with no second consumer.
### Copy the dedupe for the grid's counter — rejected
`periodTasks` already dedupes. Extending it into `periodUnique` avoids the third-copy review finding
the brain warns about.

## Risks & open points
- **Existing tests change on purpose.** `priority.spec.ts` checks the `quiet` class (:56, :168),
  and AC-11 of the priority-phase feature checks "empty ring opacity 0 unless hovered" (:92-127).
  Both are superseded by this spec's AC-5. They get updated in the same slice as the TaskRow change,
  with a comment pointing at priority-marker AC-5. No existing unit test asserts the old compact
  behaviour; `TaskRow.test.ts` gains the AC-5 test (compact, priority none → `button.priority.empty`)
  and the AC-7 spacer test.
- **Calendar perf.** Compact unselected rows without a priority now render one more `button` + SVG.
  A month is ≤ 35 cells × 4 rows, but today's week column can hold hundreds of carried rows
  (capped by `Reveal`). `calendar-perf.spec.ts` must stay within budget. If it doesn't, the
  fallback is a plain `span` in unselected compact rows that becomes a button on hover or selection.
- **Merge friction with parallel branches:**
  - **subtasks** adds a done/total count button "right after the priority dot" in `.line`. Once the
    dot moves, that count stays after the title.
  - **markdown-notes** also indents the notes box by the checkbox width. Whoever merges second
    takes `+ var(--glyph) + var(--space-3)`.
  - **notes-icon-opens** shares the `.quiet, .priority` CSS rule.
  - **swipe-navigation** reshapes CalendarGrid's `cells` (`cellsOf(...)`); `periodUnique` derives
    from whichever exists.
  - **scheduling**'s repeat glyph goes after the title with the other metadata glyphs, which is
    unaffected.
  - **priority-filter (#30)** may later make `PriorityCounter` its control. It stays display only
    here (settled). See the ordering note under Reuse (ARCH-5).
- **Brain update for learn:** the abstractions entry "Row glyph button idiom" names `.quiet` for
  the empty ring; after this feature it is `.empty` (inbox).
- The title column starts 24 px further right (14 px dot + 10 px gap), and 20 px in compact rows.
  The user accepted this in the prototype.

## Proposed ADRs
None. No architectural rule or new pattern: a UI layout change plus a presentation helper.
