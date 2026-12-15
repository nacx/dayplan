# Design: Add a task in place by clicking below the last task in the list view
Spec: ./spec.md · Exemplar feature: calendar-views' cell add (DayCell `.space` → `onaddopen` →
CalendarGrid `openLineIn`, `ui/src/lib/components/DayCell.svelte:298`, `CalendarGrid.svelte:632`) and
today-list's in-list line (`TaskList.svelte` `line`/`submitBelow`). Visual option: **B · ghost on hover**
(prototype: `design-options.html`, https://claude.ai/artifact/DeiiuKLgrzXXzAnPNA9BvS), extended to the
week and month views at the user's request.

## Overview
UI-only change in `ui/`; no API, core, store or data change. Tasks are still added through
`TaskStore.add` (`stores/tasks.svelte.ts:504`), which already appends to the end of a day when no
`after` is given.

1. A new shared component, **`AddArea.svelte`**, is "the empty area below a day's rows". A click opens
   the day's new-task line, and hovering shows the "+ Add a task" ghost hint. It takes an optional
   drop-target attachment and children (an empty-state message).
2. **DayCell** replaces its inline `<div class="space">` with `AddArea`. This is the **Extract**: the
   existing copy migrates, so week and month get the hint (AC-14).
3. **TaskList** puts an `AddArea` after its list inside the live page's `ScrollRegion`. The region and
   the `PageTrack` switch to `fill`, so the area reaches the bottom of the window (AC-2), like a week
   column.
4. The `line` state gets an **end-of-day** form, `{ parent: null }` with no `after`, rendered after the
   last row. The empty-state message moves into the area and hides while the line is open.
5. **NewTaskLine** gains an exported `focus()`, used by a repeated click (AC-11).

## Diagrams

Placement. Legend: solid accent = new, dashed = changed, grey = existing.
```mermaid
flowchart LR
  subgraph UI["ui/ (Svelte)"]
    TL["TaskList.svelte"]:::changed
    DC["DayCell.svelte"]:::changed
    CG["CalendarGrid.svelte"]:::existing
    AA["AddArea.svelte"]:::new
    NTL["NewTaskLine.svelte"]:::changed
    SR["ScrollRegion (fill)"]:::existing
    PT["PageTrack (fill)"]:::existing
    ST["TaskStore.add"]:::existing
  end
  subgraph Core["Go core via Connect API"]
    API["PlannerService.AddTask"]:::existing
  end
  TL --> PT
  TL --> SR
  TL --> AA
  TL --> NTL
  CG --> DC --> AA
  DC --> NTL
  TL -->|"add(title)"| ST
  CG -->|"submitLine"| ST
  ST --> API
  classDef new fill:#f2541b,color:#fff,stroke:#f2541b
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#333
```

Component contracts (Svelte props as types).
```mermaid
classDiagram
  class AddArea {
    +open: (() => void) | null
    +hint: boolean
    +min?: "row" | "gap" | "tight"
    +fit?: boolean
    +drop?: Attachment~HTMLElement~
    +children?: Snippet
  }
  class NewTaskLine {
    +draft: string
    +nested: boolean
    +onsubmit(title)
    +onkeydown(e)
    +onclose()
    +nudge()
    +focus()
  }
  class focus_ts {
    +focusEnd(el)
    +focusOnMount: Attachment
  }
  NewTaskLine --> focus_ts : uses
  class TaskList {
    -line: Line
    -openEnd()
    -endKeydown(e)
  }
  class DayCell {
    +adding: boolean
    +onaddopen()
  }
  TaskList --> AddArea : uses
  TaskList --> NewTaskLine : uses
  DayCell --> AddArea : uses
  DayCell --> NewTaskLine : uses
```

Happy path (AC-1, AC-3) and the blocked path (AC-9).
```mermaid
sequenceDiagram
  actor U as User
  participant A as AddArea
  participant T as TaskList
  participant L as NewTaskLine
  participant S as TaskStore
  U->>A: hover
  A-->>U: ghost "+ Add a task" (CSS :hover, hint=true)
  U->>A: click
  alt hint/open enabled (no "/" filter)
    A->>T: open()  [openEnd]
    T->>T: selectedId=null; line={parent:null}
    T->>L: mount after last row (focusOnMount)
    U->>L: type "D", Enter
    L->>T: onsubmit("D")  [submitBelow]
    T->>S: add("D", day, undefined, undefined, prio)
    S-->>T: id
    T->>T: line={after:id, parent:null}
  else "/" filter active
    A-->>U: open is null: nothing happens, no ghost
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `AddArea.svelte` | `ui/src/lib/components` | **new** (extracted from DayCell `.space`) | The empty area below a day's rows. It fills its column (`flex: 1`) with a minimum height. A click calls `open`. With `hint`, the CSS hover ghost row shows at its top. It hosts the optional drop attachment and children. |
| `DayCell.svelte` | same | changed | `.space` div → `<AddArea open={onaddopen} hint={!adding && !over} min={month ? "tight" : "gap"} fit drop={dayDropTarget({ day: () => key })} />`. The `.space` and `.month .space` CSS move into AddArea (the `min` prop). No hint when the card has the "+N more"/"Show less" toggle: the area sits below the toggle while the line opens above it (ARCH-5). |
| `TaskList.svelte` | same | changed | Live page: `<ScrollRegion fill>` with the list, then `<AddArea open={filter.filtering ? null : openEnd} hint={!filter.filtering && !line}>` holding the empty message. `PageTrack fill`. End-of-day line state, `openEnd`, `endKeydown`, and the end line rendered after the `each`. |
| `NewTaskLine.svelte` | same | changed | `export function focus()`; its attachment and `focus()` both use the shared `focusEnd` (ARCH-3). |
| `ui/src/lib/focus.ts` | `ui/src/lib` | **new** | Pays the conventions' `focusOnMount` debt row for NewTaskLine: `focusEnd(el)` (focus, caret at the end) and the `focusOnMount` attachment built on it. The popovers' copies (LinkPopover, ReminderPopover, RepeatPopover) migrate when next touched; the debt row is updated to say so. |
| `ScrollRegion`, `PageTrack` | same | reused | Their existing `fill` mode; no change. |

## Interfaces & contracts
```ts
// AddArea.svelte
let {
  open,          // a click on the area; null: the area does nothing (the list's "/" filter)
  hint = true,   // show the hover ghost (false while the line is open, or `open` is null)
  min = "row",   // minimum height: "row" (the list: calc(16px + var(--line) * 1em), one line row, so a long list always has room for the ghost), "gap" (week: --space-3), "tight" (month: --space-2)
  fit = false,   // hide the ghost where the area is shorter than it (a size container + @container query); the list passes false
  drop,          // optional drop-target attachment (DayCell's dayDropTarget)
  children,      // optional content (the list's empty-state message)
}: {
  open: (() => void) | null;
  hint?: boolean;
  min?: "row" | "gap" | "tight";
  fit?: boolean;
  drop?: Attachment<HTMLElement>;
  children?: Snippet;
} = $props();
```
Markup: `<div class="area" class:hint={hint && !!open} data-add-area onclick={() => open?.()} {@attach drop}>{@render children?.()}<div class="ghost" aria-hidden="true"><span class="plus">+svg</span><span>Add a task</span></div></div>`
(the a11y ignore comment as today; `n` is the keyboard path).
- The ghost has the same geometry as `NewTaskLine`'s row: `padding: 8px var(--space-3)`, a 17px plus
  column with `margin-right: calc(var(--glyph) + var(--space-3))`, the same svg. It inherits font and
  line height from the host, so it matches the line in the list, the week and the month.
- It shows only under `@media (hover: hover)`, on `.area.hint:hover`, with an opacity transition of
  `--motion-fast` (0 under reduced motion). The text is `--text-faint` and the plus is `--accent`.
- It shows only when it fits, and only in the cells (`fit`). `.area.fit` is a size container
  (`container-type: size`) and its ghost shows in `@container (min-height: calc(16px + 1.45em))`.
  Em in a container query resolves against the container's font, so the threshold is the ghost's own
  height in the list, the week and the month (ARCH-6). Without `fit` (the list), `.area.hint:hover .ghost`
  shows with no query. The list's `min="row"` keeps at least one row of room below a long list.
- When `children` are given (the list's empty message), the ghost follows them.

```ts
// TaskList.svelte: the line state gains a documented end-of-day form
/** after: add right after it; parent: a subtask of it (last when no after);
 *  neither (parent null, no after): the end of the day, the line shown after the last row. */
let line = $state<{ after?: string; parent: string | null } | null>(null);
const lineAtEnd = $derived(!!line && !line.after && !line.parent);

/** A click below the rows (AddArea): the line at the end of the day; one line, its draft kept. */
function openEnd(): void;
/** Keys on the end line: as lineKeydown on the last row; with no rows Tab nudges, ↑/↓ do nothing, Esc closes. */
function endKeydown(e: KeyboardEvent): void;

// NewTaskLine.svelte
export function focus(): void;
```
`indentLine` outdent (ARCH-4): `line = blockEnd(rows, to) === tasks.at(-1)?.id ? { parent: null } : { after: to, parent: null }`.

`openEnd` follows these rules:
- `view.selectedId = null`.
- If `lineAtEnd`, call `lineEl?.focus()` and stop. Otherwise set `line = { parent: null }` and keep
  `lineDraft`.
- Any open title edit was already committed by the input's blur, which fires before the click.

`submitBelow` already turns `{parent:null}` into `{after:id, parent:null}` after the first add, which
gives the chaining for free, and `add(title, undefined, undefined)` appends to the end of the day
(`rankAfterLast`). Rendering: inside `list()` after the `each`,
`{#if isLive && lineAtEnd}<NewTaskLine … onkeydown={endKeydown} />{/if}`. `lineAt` is null for the
end form (`blockEnd(rows, "")`), so the line is never rendered twice. The empty message renders inside
the AddArea when `tasks.length === 0 && !line`.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| The in-place line (type, Enter chains, blank blur closes) | reuse | `NewTaskLine`, TaskList `line`/`submitBelow`/`closeBelow` | Already the list's line. Only the end-of-day form is new. |
| Clickable empty area below a day's rows + hover hint | **extract** | `AddArea.svelte` (from DayCell `.space`) | DayCell has the area. The list would be a second copy, and the hint would need a third copy of the ghost. One component serves all three views. |
| Area reaching the window bottom | reuse | `ScrollRegion fill` + `PageTrack fill` | Already how week columns fill. |
| Add at the end of the day, priority level | reuse | `TaskList.add` → `TaskStore.add` (`rankAfterLast`) | Same as the bar. |
| Focus a mounted line | extend + extract | `NewTaskLine.focus()` on `focus.ts` `focusEnd` | The repeated click needs it. The conventions debt row asks for one shared focus attachment when NewTaskLine is next touched, so it is extracted here. |
| Nest target for Tab on the end line | reuse | `lineNestTarget`, `indentLine` via `lineKeydown` | Same as the line under the last row. |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Tenets: in place, no modal, no extra clicks | The line opens where you click. The hint is CSS only, no state and no layout shift. |
| Scroll regions, not the document (conventions) | The list stays one `ScrollRegion`, now `fill` like a week column. The document never scrolls. App's `[data-region]` reset is unchanged. |
| Paged views / peek renders content only | AddArea and the end line render only on the live page (`isLive` / `dir === 0`). The peek has no area. |
| Required callback props | `open` is required (`(() => void) \| null`, explicit null to disable), never optional with `?.`, so a missing wiring is a type error. |
| One e2e trigger per call site | e2e covers the list's AddArea (TaskList call site) and the week and month AddArea (DayCell call site). |
| UI layering (components → stores → api) | No new imports beyond components. Store calls are unchanged. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 click opens line at end, no selection | TaskList `openEnd`, AddArea | e2e |
| AC-2 whole area is the target | TaskList `ScrollRegion fill`/`PageTrack fill`, AddArea | e2e (click near the bottom of the region) |
| AC-3 Enter adds at end and chains; persists | `submitBelow`, `TaskStore.add` | e2e (reload) |
| AC-4 another day | TaskList `day`, `add` | e2e |
| AC-5 blank Enter / Esc / blur on row closes | NewTaskLine, `endKeydown`, `select→closeBelow` | e2e |
| AC-6 after a subtask block, top-level | end-line render after `each`, `add(_, undefined, undefined)` | e2e |
| AC-7 after a completed last task | same | e2e |
| AC-8 empty day | AddArea children, `endKeydown` with no rows | e2e |
| AC-9 `/` filter blocks | `open = null` while `filter.filtering` | e2e |
| AC-10 priority filter level | `add` → `prio.level` | e2e |
| AC-11 repeated click keeps one line + draft | `openEnd` → `NewTaskLine.focus()` | e2e |
| AC-12 existing paths unchanged | — | existing e2e (`add.spec.ts`, `edit.spec.ts`) stay green |
| AC-13 list hint (shows/hides, same place as line, not while filtering/line open) | AddArea | e2e (hover, `toBeVisible`, compare boxes of ghost plus and line plus) |
| AC-14 week + month hint | DayCell → AddArea | e2e (week column hover + click; month card with room; no hint on a card with "+N more") |

Acceptance (Go) tests: none. Nothing changes in the API, and adding at the end is already covered by
today-list's `TestAC1_AddGoesToToday`. The feature's `test/acceptance/list-inline-add/README.md` lists
all 14 ACs with "e2e: `test/e2e/list-inline-add.spec.ts`", as calendar-views did for AC-16. Tests that
change on purpose: none expected. `calendar-views.spec.ts` AC-16 clicks the cell's empty area by
position, which still lands on AddArea.

## Security considerations
None: no new input path. Titles go through the existing `add` (max length, trim).

## Alternatives considered
### A filler outside the region (after PageTrack, in `main`) — rejected
It leaves the region's layout alone, but with a long list the filler gets no height. The spec wants
the space after scrolling to the end, which only a filler inside the scroll region gives.
### Line anchored after the last top-level row (`{after: lastTopId}`) — rejected
`add(after)` inserts right after that task. With the priority filter or hidden completed tasks, that
isn't the end of the day (spec: "after every task already there"). The end form appends with
`rankAfterLast`.
### Ghost rendered by NewTaskLine (a `ghost` mode) — rejected
NewTaskLine is an `<li role="option">` inside a listbox. The hint must be outside the listbox and not
announced, so the ghost lives in AddArea and copies the line's two geometry values. An e2e check
(AC-13: the ghost's plus and the opened line's plus share x and y) guards the drift.
### JS measurement for "fits" — rejected for a CSS container query
`container-type: size` on a filler whose height comes from flex/min-height has no reflow or observer
cost. WebKit supports container queries.

## Risks & open points
- Size containment applies only with `fit` (the cells, which have no children), so the list's empty
  message keeps its own height. Note for build: `children` in Svelte 5 is defined whenever the tag has
  content, even an `{#if}` that renders nothing, so no behavior keys on `!children`.
- Tab then Shift+Tab on the end line: `indentLine`'s outdent sets `{after: P}`, which inserts right after
  P, not at the end of the day, when hidden or filtered tasks follow P (ARCH-4). Fixed: when P's block
  is the last block shown (`blockEnd(rows, P) === tasks.at(-1)?.id`) and the line came from the end
  (or the bar), the outdent sets the end form `{parent: null}`. That also corrects the bar's existing
  Tab/Shift+Tab path the same way.
- `fill` on the list's region changes its height from "content" to "leftover". The peek
  (`height: 100%`) is now window-high: harmless (`overflow: hidden`). The `?` shortcuts button sits in
  main's bottom padding, outside the region. Perf specs (`reorder-perf`, `swipe-perf`) re-run in build.
- Native drag over the area doesn't update `:hover` in WebKit, so the ghost doesn't show during a
  drag. If it does on some build, the drop tint and ghost would overlap. Noted for the e2e drag specs.

## Proposed ADRs
None: no architectural rule changes; AddArea is a component extraction.
