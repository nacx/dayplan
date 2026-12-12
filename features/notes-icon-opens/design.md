# Design: Open notes by clicking the notes icon
Spec: ./spec.md · Exemplar feature: priority dot click (#26, commit `4a1676e`): a row glyph turned into a `tabindex="-1"` button that stops propagation and calls a row callback.

## Overview
A UI-only change inside one component. In `ui/src/lib/components/TaskRow.svelte`, the notes glyph changes from a `<span role="img" aria-label="Has notes">` to a `<button>`. A click calls the **existing** `onexpand` callback, the same one the disclosure chevron uses, after `stopPropagation()`. Everything the spec asks for then comes from the existing parents with no change: select, toggle, one row open at a time, the caret in the notes, saving on collapse, and the same behaviour in the list (`TaskList.expand`) and the calendar (`CalendarGrid.expand` through `DayCell`).
The glyph keeps its position and its faint colour. It gets the shared hover pad and a tooltip (**visual option A, "Quiet button"**, chosen by the user). No API, core, store or data change.

## Diagrams
Placement. Legend: solid accent = changed, grey = existing. Nothing is new.
```mermaid
flowchart LR
  classDef changed stroke:#f2541b,stroke-width:2px,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999,color:#333
  subgraph UI["ui/ (Svelte)"]
    TL["TaskList.svelte<br/>expandedId, expand(id)"]:::existing
    CG["CalendarGrid.svelte<br/>expand(day,id)"]:::existing
    DC["DayCell.svelte"]:::existing
    TR["TaskRow.svelte<br/>notes glyph → button"]:::changed
    AC["actions.ts<br/>rowActions.saveNotes"]:::existing
    ST["stores/tasks.svelte.ts"]:::existing
  end
  API["lib/api/client.ts → Connect API"]:::existing
  TL -->|"onexpand"| TR
  CG --> DC -->|"onexpand"| TR
  TR -->|"onnotes (existing)"| TL
  TR -->|"onnotes (existing)"| DC
  TL --> AC
  DC --> AC
  AC --> ST --> API
```
Interfaces: no new interface. The row's existing callback is reused.
```mermaid
classDiagram
  class TaskRowProps {
    expanded: boolean
    onexpand() void
    onselect() void
  }
  class TaskList { expand(id) }
  class CalendarGrid { expand(day, id) }
  TaskList --> TaskRowProps : passes onexpand
  CalendarGrid --> TaskRowProps : passes onexpand (via DayCell)
```
Happy path (AC-1/AC-2), and a click on a glyph when another row is open (AC-3).
```mermaid
sequenceDiagram
  actor U as User
  participant G as notes glyph (TaskRow)
  participant P as TaskList / CalendarGrid
  participant N as notes textarea
  U->>G: click
  G->>G: e.stopPropagation() (no row onselect/onedit)
  G->>P: onexpand()
  P->>P: select row, toggle expandedId (id or null)
  alt opening (incl. another row was open: it collapses, its field unmount saves)
    P-->>N: expanded=true → textarea renders, focus effect puts caret in it
  else closing
    P-->>N: expanded=false → field removed, notesField attachment saves typed text
  end
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `TaskRow.svelte` notes glyph | UI, `ui/src/lib/components` | changed | Render the glyph as a button. A click stops propagation and calls `onexpand`. It exposes `aria-expanded` and a tooltip, and gets option A styling |
| `TaskRow.svelte` header comment (line ~21) | UI | changed | Say the notes glyph also toggles the notes |
| `TaskList.svelte`, `CalendarGrid.svelte`, `DayCell.svelte` | UI | unchanged | They already own the toggle and selection |
| `TaskRow.test.ts` | UI unit test | changed | The glyph is a button with its name and expanded state; a click calls `onexpand`, not `onselect`/`onedit` |
| `test/e2e/notes-glyph.spec.ts` | e2e | new | AC-1 to AC-7 |
| `test/e2e/notes.spec.ts`, `keyboard.spec.ts`, `command.spec.ts` | e2e | changed | Glyph locators `getByRole("img", { name: "Has notes" })` → `getByRole("button", { name: "Show notes" })` (notes.spec.ts:44,63,86,90; keyboard.spec.ts:114; command.spec.ts:64). Disclosure locators at notes.spec.ts:64 and :75 gain `exact: true` |
| `test/acceptance/notes-icon-opens/README.md` | tests | new | Lists AC-1 to AC-7, all tested in e2e (UI-only feature, no API behaviour to test) |

## Interfaces & contracts
The markup contract that the test writer and the implementer rely on:
```svelte
{#if task.notes && full}
  <button
    type="button"
    class="glyph notes-glyph"
    aria-label="Show notes"
    aria-expanded={expanded}
    title="Notes (⇧↩)"
    tabindex="-1"
    onclick={(e) => { e.stopPropagation(); onexpand(); }}
  >
    <svg viewBox="0 0 14 14" aria-hidden="true"><path d="M3 4.5h8M3 7h8M3 9.5h5" /></svg>
  </button>
{/if}
```
- **Accessible name:** "Show notes". It stays the same when the row is open; the state is carried by `aria-expanded`. It differs from the disclosure's "Notes" (spec AC-5). Playwright's `name` matches substrings case-insensitively, so `getByRole("button", { name: "Notes" })` would also match "Show notes" on a row that has notes. Every Playwright locator for the disclosure therefore uses `{ name: "Notes", exact: true }`: the existing ones at `test/e2e/notes.spec.ts:64` and `:75`, and every one in the new spec. Unit tests (testing-library) match names exactly, so `TaskRow.test.ts:86-94` is unaffected. Any notes-related name would contain "notes", so renaming doesn't avoid this.
- **Tooltip:** `title="Notes (⇧↩)"`, following the delete button's `"Delete (⌘⌫)"` pattern of naming the keyboard path.
- **`onexpand` doc comment:** becomes "The disclosure or the notes glyph was clicked, or Esc left the notes field: expand or collapse."
- **CSS (option A):**
  ```css
  .notes-glyph { padding: 3px; margin: -3px; border-radius: var(--radius); }  /* joins the .quiet, .priority hit-area rule */
  .notes-glyph:hover { background: var(--surface-hover); color: var(--text); }
  ```
  The glyph keeps `.glyph`'s `--text-faint` colour at rest and when open. It has no opacity rule, so it stays visible as today. The hit area grows without moving the layout (−3px margin). This is the same pattern as `.priority`.

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Toggle, select, single expansion, notes focus | Reuse | `onexpand` → `TaskList.expand` (`TaskList.svelte:319`), `CalendarGrid.expand` (`:215`) | The spec requires the same behaviour as the disclosure, and this is the disclosure's path |
| Save on collapse | Reuse | `notesField` attachment, `saveNotes` (`TaskRow.svelte:~240`) | Already runs when the field unmounts |
| Clickable glyph pattern | Reuse | `.priority` button markup and the hit-area CSS (`TaskRow.svelte:349-363, 636-649`) | The same idiom (button, `tabindex=-1`, `stopPropagation`, −3px pad, hover background) |
| Tooltip with a shortcut | Reuse | `title` like `"Delete (⌘⌫)"` (`TaskRow.svelte:417`) | Existing convention |

No extraction: the glyph and the disclosure share a callback, not duplicated logic.

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| The UI reaches the core only through `client.ts` | No backend calls are added. Notes still save through the existing store path |
| Plain types and no new seams | No new interface or prop. The existing callback is reused |
| Tenets: in place, minimum clicks, keyboard parity, quiet glyphs | Expands in place in one click. Shift+Enter stays the keyboard path and the tooltip names it. The glyph is unchanged at rest (option A) |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 click opens, caret in notes | TaskRow glyph → `TaskList.expand` | e2e (+ unit: click calls `onexpand`) |
| AC-2 second click closes and saves | TaskRow glyph, `notesField` save | e2e (reload check) |
| AC-3 one row open | `TaskList.expand` (single `expandedId`) | e2e |
| AC-4 doesn't edit the task | `stopPropagation` in the glyph handler | e2e (title not an input, fields unchanged) + unit (`onedit`/`onselect` not called) |
| AC-5 button, name, expanded state | TaskRow markup | unit + e2e |
| AC-6 week and month | TaskRow via DayCell → `CalendarGrid.expand` | e2e (week wide column; month selected compact row) |
| AC-7 old paths unchanged | Disclosure, Shift+Enter, Esc | e2e (existing specs still pass + one regression check) |

## Security considerations
None: a local UI event handler with no new input, data or network surface.

## Alternatives considered
### Make the whole "title + glyph" area a toggle — rejected
A click on the title edits it (tenet: in-place editing). Overloading that click would break editing.
### Replace the disclosure with the notes glyph on rows that have notes — rejected
The spec keeps the disclosure unchanged (non-goal). It would also leave rows without notes inconsistent with rows that have them.
### Visual options B (paired hover) and C (row-aware, accent chip when open) — not chosen
The user picked A: the quietest, and an exact reuse of the existing hover-pad pattern. B and C are in `design-options.html`.

## Risks & open points
- Critique (architecture reviewer): ARCH-1 (disclosure locators would match "Show notes") was fixed above, and ARCH-2 (the save path in the diagram) was fixed. ARCH-3 (one-line class bodies) needed no change, because mmdc renders the diagram.
- **Clicking the glyph while editing the title of the same row.** The mousedown blurs the title input, and `onblur` → `end("none")` commits it. Then the click toggles the notes. If WebKit does not blur on a mousedown over a `tabindex=-1` button, the title stays in edit mode. Mitigation: the e2e covers this edge case, and if it fails the handler commits explicitly first. The priority dot has the same path today.
- **Parallel work:** markdown-notes (#17) and subtasks (#8) also change TaskRow. This change is limited to the glyph's markup and CSS, so a small rebase is expected.
- `test/acceptance/today-list/README.md` AC-16 still says Space expands. That is stale and out of scope; it goes to the learnings inbox.

## Proposed ADRs
None (no new pattern; it reuses the priority-dot idiom).
