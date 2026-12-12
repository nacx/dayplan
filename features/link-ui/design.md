# Design: Link tasks by click and color the link glyphs
Spec: ./spec.md · Exemplar feature: notes-icon-opens (d0e8f45: a row glyph becomes a button that
drives a view callback) and dependencies (#27: the `l` flow, `LinkPopover`, `Popover`).

## Overview
UI only: no proto, core or store change. Four things change in `ui/`:

1. **TaskRow**: the link glyph becomes one `<button>` whose state is blocked, linked or none.
   - Its color comes from two new tokens.
   - With no links it is a quiet control: faint, and shown on hover or selection like the empty
     priority ring.
   - A click calls a new `onlink(anchor)` prop, passing the row's own `<li>` as the anchor.
2. **A shared `Linking` holder** (`lib/linking.svelte.ts`) keeps which task the popover is open on.
   - `toggle` reopens or closes it.
   - TaskList moves its local `linking` state onto it.
   - CalendarGrid adopts it to gain `l`, the glyph click and its own `LinkPopover` mount.
3. **Popover** gains an optional `inside` predicate, so a press on the open row's own glyph doesn't
   count as "outside". Without it, the pointerdown would close the popover and the click would reopen
   it (AC-9). `LinkPopover` supplies the predicate, so neither view knows about it.
4. **The pending duty** from conventions.md "Do NOT imitate":
   - The ID-based row entry points ignore IDs no longer in `store.tasks`: in TaskList `expand`, `edit`,
     `openLink` and `linkFromRow` (its `select(i)` takes an index from a live row, so it's out of scope),
     and in CalendarGrid `select`, `expand`, `edit` and `linkFromRow`.
   - TaskRow's notes-glyph blank-title guard goes away.
   - The link glyph would otherwise need a third copy of that guard (a click on an edited row whose
     title is blank deletes the task).

The chosen visual option is **A · Colored ink with rose + blue** (see Alternatives). The glyph keeps
its shapes, place and 14px size and only gains color.

## Diagrams

Placement: which parts of `ui/` change. Everything is inside the UI layer, and the API, core and store
are untouched.
```mermaid
flowchart LR
  classDef new fill:#f2541b,stroke:#f2541b,color:#fff
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#eee,stroke:#999,color:#333
  subgraph UI["ui/src (Svelte UI layer)"]
    direction LR
    subgraph Views
      TL["TaskList.svelte"]:::changed
      CG["CalendarGrid.svelte"]:::changed
      DC["DayCell.svelte"]:::changed
    end
    TR["TaskRow.svelte · link glyph button"]:::changed
    LK["lib/linking.svelte.ts · Linking"]:::new
    LP["LinkPopover.svelte"]:::changed
    PO["Popover.svelte · inside?"]:::changed
    TK["styles/tokens.css · --link-blocked, --link-linked"]:::changed
    ST["lib/stores/tasks.svelte.ts · TaskStore"]:::existing
  end
  API["Connect API (unchanged)"]:::existing
  TL --> LK
  CG --> LK
  TL --> TR
  CG --> DC --> TR
  TL --> LP
  CG --> LP
  LP --> PO
  LP --> ST
  TR -.-> TK
  ST --> API
```
Legend: solid orange = new, dashed orange = changed, grey = existing and unchanged.

Types and props: the new holder, and the props added to TaskRow, DayCell and Popover.
```mermaid
classDiagram
  class Linking {
    +current: LinkTarget | null
    +open(id: string, anchor: HTMLElement) void
    +toggle(id: string, anchor: HTMLElement) void
    +close() void
  }
  class LinkTarget {
    +id: string
    +anchor: HTMLElement
  }
  class TaskRowProps {
    +blocked: boolean
    +linked: boolean
    +links: TaskLink[]
    +onlink(anchor: HTMLElement) void
  }
  class DayCellProps {
    +onlink(id: string, anchor: HTMLElement) void
  }
  class PopoverProps {
    +anchor: HTMLElement
    +onclose() void
    +label: string
    +inside?(target: Node) boolean
  }
  class TaskList
  class CalendarGrid
  class LinkPopover
  Linking --> LinkTarget
  TaskList --> Linking : owns one
  CalendarGrid --> Linking : owns one
  TaskList --> TaskRowProps : passes onlink
  CalendarGrid --> DayCellProps : passes onlink
  DayCellProps --> TaskRowProps : forwards
  LinkPopover --> PopoverProps : passes inside
```

The main flow: clicking a glyph opens the popover, and a second click closes it (AC-6, AC-9).
```mermaid
sequenceDiagram
  actor U as User
  participant W as window (Popover capture)
  participant R as TaskRow (link glyph)
  participant V as TaskList / CalendarGrid
  participant K as Linking
  participant P as LinkPopover / Popover
  U->>R: click glyph (row A, popover closed)
  R->>R: stopPropagation · end edit if editing
  R->>V: onlink(rowLi)
  V->>V: ignore if A not in store.tasks · select A
  V->>K: toggle(A, rowLi)
  K-->>V: current = {A, rowLi}
  V->>P: mount (task A, anchor rowLi)
  alt press on A's glyph again
    U->>W: pointerdown on A's glyph
    W->>P: inside(target) is true · stay open
    U->>R: click
    R->>V: onlink(rowLi)
    V->>K: toggle(A, rowLi) closes
    K-->>V: current = null
    V->>P: unmount
  else press on B's glyph
    U->>W: pointerdown on B's glyph
    W->>P: inside(target) is false
    P->>V: onclose()
    V->>K: close()
    U->>R: click B's glyph
    R->>V: onlink(rowLiB) · select B
    V->>K: toggle(B, rowLiB) opens on B
  end
```

The `l` key in a calendar view, and its closing rules (AC-12, AC-15).
```mermaid
sequenceDiagram
  actor U as User
  participant G as CalendarGrid
  participant K as Linking
  participant P as LinkPopover
  participant S as TaskStore
  U->>G: l (row A selected, not editing)
  G->>G: anchor = live.querySelector('li[aria-selected="true"]')
  G->>K: open(A, anchor)
  G->>P: mount (task = selectedTask, day = view.focused)
  U->>P: choose B
  P->>S: link(A, B, kind)
  S-->>G: links change, so A's glyph re-renders in place
  alt selection moves or the period changes
    G->>K: close() (linkTask is gone / shownPeriod effect)
    G->>P: unmount
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `Linking` | `ui/src/lib/linking.svelte.ts` | new | A rune holder for `{id, anchor}` with `open`/`toggle`/`close`. No store import (conventions.md:62). |
| `TaskRow.svelte` | `ui/src/lib/components` | changed | One link glyph `<button>` (state classes `blocked`/`linked`/`none`), the `onlink` prop, names and tooltips, token colors, done-row dimming, quiet when there are no links. The notes glyph's blank-title guard is removed. |
| `TaskList.svelte` | `ui/src/lib/components` | changed | Replaces the local `linking` `$state` with `new Linking()`. `onlink` → `linkFromRow(id, el)`. `expand`, `edit`, `openLink` and `linkFromRow` ignore unknown IDs (`select(i)` is index-based, out of scope). |
| `CalendarGrid.svelte` | `ui/src/lib/components` | changed | `new Linking()`, the `linkTask` derived and the close effect, `l` in `keydown`, the `l` → link hint, a `<LinkPopover>` after `<PageTrack>`, closing in the `shownPeriod` effect, the `onlink` prop on the live DayCells (NOOP on the peek). `select`, `expand`, `edit` and `linkFromRow` ignore unknown IDs. |
| `DayCell.svelte` | `ui/src/lib/components` | changed | New `onlink(id, anchor)` prop, forwarded as `onlink={(el) => onlink(task.id, el)}`. |
| `Popover.svelte` | `ui/src/lib/components` | changed | Optional `inside?: (target: Node) => boolean`. A press for which it returns true is not an outside press. |
| `LinkPopover.svelte` | `ui/src/lib/components` | changed | Passes `inside={(t) => isLinkToggle(t, anchor)}` to Popover. |
| `tokens.css` | `ui/src/styles` | changed | `--link-blocked` and `--link-linked`, in light and dark. |
| `docs/design.md` | docs | changed | The Glyphs bullet: link glyphs are colored (rose for blocked, blue for linked) and the link glyph opens the popover. The Keys section: `l` (link the task to another) moves from "The list also has" into the shared row-key table for list, week and month, together with the calendar `HINTS` (conventions Checklists). |

## Interfaces & contracts

```ts
// ui/src/lib/linking.svelte.ts
/** The task a view's link popover is open on, and the row it's anchored to. */
export interface LinkTarget {
  id: string;
  anchor: HTMLElement;
}

/** One per view (TaskList, CalendarGrid). Holds no store and no task data. */
/** The attribute that marks a row's link glyph (TaskRow sets it, `isLinkToggle` matches it). */
export const LINK_TOGGLE = "data-link-toggle";

/** Whether `target` is the link glyph inside `anchor` (that row's own toggle). Unit-tested. */
export function isLinkToggle(target: Node, anchor: HTMLElement): boolean;

export class Linking {
  current: LinkTarget | null; // $state
  /** Opens (or moves) the popover onto task `id`, anchored to `anchor`. */
  open(id: string, anchor: HTMLElement): void;
  /** The glyph's click: closes the popover if it's open on `id`, else opens it there. */
  toggle(id: string, anchor: HTMLElement): void;
  close(): void;
}
```

```ts
// TaskRow.svelte — added prop (required, like onunlink; the peek passes NOOP)
/** The link glyph was clicked: open or close the link popover on this row, anchored to `anchor`. */
onlink: (anchor: HTMLElement) => void;

// DayCell.svelte — added prop
onlink: (id: string, anchor: HTMLElement) => void;

// Popover.svelte — added optional prop
/** A press on a target for which this is true isn't an outside press (the anchor's own toggle). */
inside?: (target: Node) => boolean;
```

**Link glyph markup (TaskRow).** It replaces the `{:else if blocked}` / `{:else if linked}` spans. It
is rendered when `full` (as today), and is **one element** in all three states, so the `inside` check
and hover state survive a change of state:

```svelte
{#if full}
  <button type="button" class="glyph link" class:blocked class:linked={!blocked && linked}
    class:quiet={!blocked && !linked} {...{ [LINK_TOGGLE]: "" }}
    aria-label={linkName} title="{linkName} · link (l)" tabindex="-1"
    onmousedown={(e) => { if (editing) e.preventDefault(); }}
    onclick={(e) => { e.stopPropagation(); if (editing) end("none"); onlink(row); }}>
    {#if blocked}<svg …slashed circle…/>{:else}<svg …chain…/>{/if}
  </button>
{/if}
```
- `linkName`:
  - blocked: `blockedTip` ("Blocked by N task(s)").
  - linked: "Linked to N task(s)", where N = `links.length` (live links, which the store already
    filters).
  - none: "Link task".
- The names keep the substrings "Blocked" and "Linked", so `links.spec.ts`'s helpers only change role
  (`img` → `button`). "Link task" contains neither.
- **No `aria-expanded`**: calendar-views locates the cell's "+N more" by `button[aria-expanded]`. No
  `aria-haspopup` either (nothing else uses it).
- `mousedown` `preventDefault` while editing follows the abstractions.md glyph idiom. Ending the edit
  shrinks the title input, which would move the glyph out from under the pointer before the click.
- Order on the row is unchanged: after the carried-over glyph, before the notes glyph.

**CSS (TaskRow)**:
```css
.glyph.link.blocked { color: var(--link-blocked); }
.glyph.link.linked  { color: var(--link-linked); }
.glyph.link { padding: 3px; margin: -3px; border-radius: var(--radius); }   /* shared hit area */
.glyph.link:hover { background: var(--surface-hover); }
/* A completed task's link glyph is dimmed like its priority dot. */
.row.done .link:not(.quiet) svg { opacity: 0.5; }
```
- The none state reuses `.quiet`: opacity 0, shown by `.row:hover .quiet, .row.selected .quiet`, with
  `--text-muted`.
- The `.glyph.blocked { color: var(--text-muted) }` rule is removed.
- In practice the hit-area rule joins the `.quiet, .priority, .notes-glyph` selector list rather than
  being a copy.

**Tokens** (`tokens.css`, next to `--priority-*`):

| Token | Light | Dark | Min contrast (light / dark) over bg, surface, selected and hover |
|---|---|---|---|
| `--link-blocked` | `#e11d48` (rose) | `#fb7185` | 3.85 / 4.92 |
| `--link-linked` | `#2563eb` (blue) | `#6ea8fe` | 4.23 / 5.49 |

- They have the comment "Link glyphs: rose for blocked (apart from --priority-high and --error) and
  blue for linked."
- Rose `#e11d48` vs `--priority-high` `#d33a2c`: the hue differs by about 15° (pink-red vs orange-red),
  and the shapes differ (a slashed ring vs a filled dot).

**Views:**
- TaskList:
  ```ts
  const linking = new Linking();
  const linkTask = $derived(linking.current && linking.current.id === view.selectedId
    ? tasks.find((t) => t.id === linking.current?.id) : undefined);
  function openLink(id) { // `l`
    if (!live(id)) return;
    const a = document.getElementById(`task-${id}`);
    if (a) linking.open(id, a);
  }
  function linkFromRow(id, el) { // glyph
    if (!live(id)) return;
    closeBelow();
    view.selectedId = id;
    linking.toggle(id, el);
  }
  ```
  - `live(id)` = `store.tasks.some((t) => t.id === id)`.
  - The offset effect and the close effect call `linking.close()`.
- CalendarGrid:
  ```ts
  const linkTask = $derived(linking.current && selectedTask?.id === linking.current.id
    ? selectedTask : undefined);
  ```
  - `l` → `linking.open(selectedTask.id, live.querySelector('li[aria-selected="true"]'))`. The
    selected echo row's id isn't `task-<id>`, so the anchor is found in `live`, never by id.
  - Glyph → `linkFromRow(day, id, el)` = `select(day, id)`, then `linking.toggle(id, el)`.
  - The popover renders after `<PageTrack>` with `day={view.focused}`.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Link picker UI | reuse | `LinkPopover.svelte` | Same contents as `l` (spec). Only the `inside` pass-through is added. |
| Anchored overlay | extend | `Popover.svelte` + `inside?` | The anchor-toggle is generic: the planned date popover will have the same pointerdown/click race. An optional prop keeps every caller as is. |
| "Which task the popover is on" state | new (shared by 2 views) | `lib/linking.svelte.ts` `Linking` | TaskList has it inline, and CalendarGrid would copy it along with the new toggle rule. A rune holder like `grace.svelte.ts`/`pager.svelte.ts`. Each view keeps its own derived and close rules (their triggers differ). |
| Clickable row glyph | reuse | Row glyph button idiom (abstractions.md) | `tabindex=-1`, `aria-label` + `title` with the key, `stopPropagation`, the shared hit area, SVG `pointer-events: none`, `mousedown` preventDefault while editing. |
| Hover/selected reveal | reuse | `.quiet` in TaskRow | Same as the empty priority ring (spec: "like the empty priority ring"). |
| Done dimming | reuse | the `.row.done .priority` rule pattern | Same 0.5 opacity on the SVG. |
| Colors | new tokens | `tokens.css` `--link-*` | The `--priority-*` pattern. Reusing `--priority-high`/`--error` would conflate meanings (spec). |
| Blank-title guard on row toggles | **extract (pending duty)** | The ID-based entry points of TaskList (`expand`, `edit`, `openLink`, `linkFromRow`) and CalendarGrid (`select`, `expand`, `edit`, `linkFromRow`) ignore unknown IDs. The notes-glyph guard in TaskRow is removed. | conventions.md "Do NOT imitate": "The next feature touching row selection does it." The link glyph's click while editing would otherwise need a third copy. |
| Shared e2e helpers | extend | `test/e2e/fixtures.ts` | `seedLink` and the glyph locators move there from `links.spec.ts` (two specs need them, conventions.md:97). |

## Architecture compliance
| Rule (from architecture.md / conventions) | How this design honors it |
|---|---|
| Headless core, and the UI is only an adapter over the API | No core or API change. Link and unlink still go through `TaskStore` → the existing RPCs. |
| UI modules don't import the store from helpers (conventions.md:62) | `Linking` holds only `{id, anchor}`. |
| Tokens only, never raw colors (conventions.md:48) | The two new tokens have light and dark values. Components use `var(--link-*)`. |
| One shared popover look (abstractions: Popover) | Both views mount the same `LinkPopover` → `Popover`. |
| Popovers render outside `PageTrack` (conventions.md:54) | CalendarGrid mounts it after `<PageTrack>`, as TaskList does. |
| Peek renders content only (conventions.md:54) | The peek DayCells get a NOOP `onlink`. |
| Don't render what a layout hides (conventions.md:48) | The glyph renders only when `full`, so unselected compact rows have none (AC-14). The quiet none state is one small button per full row, like the disclosure. |
| Accessible names need a role (conventions.md:63) | A `<button>` with `aria-label`. Tests use `getByRole("button", { name })`. |
| Tenets: in place, no modals, no extra clicks, minimal chrome | One click from the glyph. The state is shown without a new element. Nothing is added to rows at rest. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 blocked colored | TaskRow CSS, tokens | e2e (computed `color` = `--link-blocked` ≠ the `--priority-high` dot fill, light + dark via `emulateMedia`) |
| AC-2 linked colored | TaskRow CSS, tokens | e2e (depends-on, blocks and finished-blocker cases. The color ∉ {blocked, priority-*, accent}, light + dark) |
| AC-3 blocked wins | TaskRow | e2e (one `[data-link-toggle]` per row, named Blocked…) + unit (TaskRow.test.ts) |
| AC-4 not color alone | TaskRow | e2e (names and tooltip count) + unit (different SVG paths per state) |
| AC-5 done dims | TaskRow CSS | e2e (computed SVG opacity 0.5 on a done linked row, 1 on an open one) |
| AC-6 click opens | TaskRow, TaskList, Linking | e2e |
| AC-7 hidden on unlinked | TaskRow `.quiet` | e2e (opacity 0 at rest, 1 hovered/selected, click opens) |
| AC-8 link by mouse | TaskRow, TaskList, LinkPopover | e2e (click glyph, radio, option, glyph becomes Blocked, ⌘Z) |
| AC-9 click again closes | Popover `inside`, LinkPopover, Linking.toggle | e2e + unit (Popover.test.ts: `inside` press doesn't close; linking.test.ts: `toggle` and `isLinkToggle`) |
| AC-10 no side effects | TaskRow `stopPropagation` | e2e (not expanded, no textbox, unchanged) |
| AC-11 keyboard unchanged | TaskList | existing `links.spec.ts` (role changes only) |
| AC-12 `l` in calendar | CalendarGrid, Linking | e2e (week and month, incl. a carried-over echo row as the anchor) |
| AC-13 glyph click in calendar | DayCell, CalendarGrid | e2e |
| AC-14 compact rows clean | TaskRow `full` | e2e (month: no glyph hovered or not, glyph when selected, click opens) |
| AC-15 calendar closes | CalendarGrid effects | e2e (the selection moves because another client deletes the row's task; the period changes by a swipe on another cell. While the popover is open its filter has the keys, so `j`/`→` can't drive it) |
| AC-16 calendar hints | CalendarGrid hints | e2e (footer has `l` link) |
| AC-17 tokens, both themes | tokens.css | e2e (resolve both tokens in light/dark, compute the contrast ratio over bg, surface, selected and hover ≥ 3) |

There is no API AC. `test/acceptance/link-ui/README.md` lists every AC with "e2e" as its home, as
notes-icon-opens does. The new specs go in `test/e2e/link-click.spec.ts` (list + glyph colors) and in
the calendar section of the same file. Existing `links.spec.ts` and `swipe.spec.ts` use of `l` stay.
`links.spec.ts` imports the moved helpers.

## Security considerations
None beyond the existing UI. No new input, no new I/O, no HTML injection (names are text attributes).

## Alternatives considered
The user compared three options in the interactive prototype (`design-options.html`, glyphs at app
scale after v1 rendered them oversized) and picked **A · Colored ink** with the **rose + blue** palette.
### B · Tinted disc: rejected
The glyph on a 20px disc of its color was the most noticeable, but heavier next to the title, and busy
beside a high-priority dot (tenet 11).
### C · Count chip: rejected
Icon plus the number of blockers or links, like the subtasks count, was the most informative. But it
adds digits to every linked row (against "glyphs, never badges with text") and is the widest in week
cells.
### Toggle via a "closed by this press" flag in the view: rejected
It keeps Popover untouched, but it needs gesture bookkeeping across pointerdown and click (a press
elsewhere followed later by a glyph click would be swallowed). The `inside` predicate is stateless.
### Treat any press inside the anchor row as inside: rejected
A click on the open row's title would then start editing with the popover still open.
Only the glyph toggles.
### Red + teal / crimson + violet palettes: rejected
Red sat closest to `--priority-high`, and teal had the lowest contrast (3.5:1). Crimson + violet had
the highest contrast. The user picked rose + blue.

## Risks & open points
- **Pending-duty scope.** Making the ID-based entry points ignore unknown IDs touches every caller in both
  views. It is small, but it's its own slice. Two e2e tests guard the behavior that moves (added in
  review round 1, because no blank-title e2e test existed before): `link-click.spec.ts` "AC-6: a glyph
  click on a row whose title was cleared deletes it and opens nothing" (the day list's link glyph) and
  `notes-glyph.spec.ts` "a notes glyph click in the week on a row whose title was cleared deletes it"
  (CalendarGrid's notes toggle).
- **The echo row anchor in the calendar.** `l` finds the anchor as the selected `<li>` in `live`. If
  no row is aria-selected (for example "+N more" is selected), `l` does nothing.
- **Mount cost of the quiet glyph** (conventions.md:48): the none-state button renders at opacity 0 on
  every full row, like the disclosure. Before merge, run the `@perf` list and calendar specs
  (`reorder-perf`, `calendar-perf`, `swipe-perf`) on a quiet machine. Nothing changes if they stay in
  budget.
- **e2e locator churn.** `links.spec.ts` changes `img` → `button` in its helper (about 30 call sites,
  through one helper after the move). New "Link task" locators must use `exact: true`, because
  `/Unlink/` and "Linked" overlap.
- **Real-app check is a human step** (learnings): clicking the glyph in the installed app, in the list
  and in the week view.
- docs/design.md's "quiet glyphs" wording is updated, not broken: the glyphs stay small, textless and
  quiet in size. No ADR: no architectural rule changes.

## Proposed ADRs
None. (The next free number would be 0025: 0022 is claimed by recurring-tasks/scheduling, and 0024 is
in the reminders worktree.)
