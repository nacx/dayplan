# Design: Hide the keyboard shortcuts behind a ? help icon
Spec: ./spec.md · Exemplar feature: 2a69f65 ("N done" toggle: App-level key + header control + `aria-pressed`) and a65ed2d (priority filter: App-level keys, Esc composition), with LinkPopover's self-toggle (`inside`) for the anchored popover.

Visual option: **C placement with A's popover** (chosen by the user from `design-options.html`, published at https://claude.ai/artifact/XpcDMx8bLka2hazNkzoekM, "Chosen" tab). A small round `?` button is fixed to the viewport's bottom-right corner, within the bottom 32 px strip that `main`'s padding (`--space-6`) already keeps free in every view, so it never covers content (see "Corner button CSS contract"). It opens the shared anchored `Popover` (A's look: a "Keyboard shortcuts" title with the view's name, four groups in two columns, keys right-aligned in one column and labels in the next) above itself, kept inside the window by `placePopover`. Why: the corner keeps the view's chrome minimal (tenet 7) and stays in the same place in every view, and A's popover was the most scannable and reuses `Popover`. Panel labels: ␣ is "next status" and ⇧S is "pick status" (settled).

## Overview
The footer of key hints (`Hints.svelte`, rendered at the end of `TaskList` and `CalendarGrid`) goes away. Its per-view data moves from the two views into a pure module, `ui/src/lib/shortcuts.ts`, as `shortcutsFor(mode)`, grouped by purpose (Move, Edit, Status, View). A new `ShortcutHelp.svelte` component (the corner button plus a `Popover` holding the groups) is rendered **once by `App.svelte`**, outside the views, because the views' header remounts on a list↔grid switch. App owns the open state (`let help = $state(false)`), toggles it with `?` in its existing window `keydown`, closes it on Esc there (before the views' handlers, through `preventDefault`), and closes it with an `$effect` on `view.mode`. The popover takes no focus on open, so every other key keeps reaching the view (the panel isn't modal). A click inside it focuses its root (`Popover`'s `tabindex="-1"`); keys still pass through to the view then, by design, because it holds no controls (the explicit exception to conventions' "Popover keys", recorded in ADR 0026), and Esc closes it through `Popover`'s own handler, focus going back to the `?` button (harmless: the views act on `view.selectedId`, not on focus). Outside presses close it through `Popover`'s existing capture listener; the button's own press is claimed with `inside`, so a click toggles it instead of closing it and reopening it (the LinkPopover pattern). It is a UI-only change: no API, no core, no store.

## Diagrams

Placement: the UI layer only; new in solid accent, changed dashed, existing grey.
```mermaid
flowchart LR
  subgraph UI["ui/src (Svelte)"]
    App["App.svelte<br/>(help state, ? / Esc keys,<br/>close on view.mode)"]:::changed
    SH["ShortcutHelp.svelte<br/>(corner ? button + panel)"]:::new
    Pop["Popover.svelte"]:::existing
    SC["lib/shortcuts.ts<br/>shortcutsFor(mode)"]:::new
    View["lib/view.svelte.ts<br/>ViewState.mode"]:::existing
    TL["TaskList.svelte<br/>(drops Hints + HINTS)"]:::changed
    CG["CalendarGrid.svelte<br/>(drops Hints + hints)"]:::changed
    H["Hints.svelte"]:::removed
  end
  App --> SH
  SH --> Pop
  SH --> SC
  App --> View
  SC -.->|type only| View
  App --> TL
  App --> CG
  classDef new fill:#f2541b22,stroke:#f2541b,stroke-width:2px
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3
  classDef existing fill:#eee,stroke:#999
  classDef removed fill:#fff,stroke:#999,stroke-dasharray:2 2,color:#999
```
Legend: solid accent = new, dashed accent = changed, grey = existing, dotted grey = removed.

Types and components introduced (TS module + Svelte props).
```mermaid
classDiagram
  class Shortcut {
    keys: string[]
    label: string
  }
  class ShortcutGroup {
    name: "Move" | "Edit" | "Status" | "View"
    items: Shortcut[]
  }
  class shortcuts_ts {
    <<module>>
    shortcutsFor(mode: ViewMode) ShortcutGroup[]
  }
  class ShortcutHelp {
    <<component>>
    mode: ViewMode
    open: boolean
    ontoggle() void
    onclose() void
  }
  class Popover {
    <<component>>
    anchor: HTMLElement
    onclose() void
    label: string
    inside(target: Node) boolean
  }
  ShortcutGroup --> Shortcut
  shortcuts_ts --> ShortcutGroup
  ShortcutHelp --> shortcuts_ts : uses
  ShortcutHelp --> Popover : renders
  App --> ShortcutHelp : renders, owns open
```

AC-4/AC-6/AC-7: keys while the panel is open (happy path, and Esc with a row popover open).
```mermaid
sequenceDiagram
  actor U as User
  participant W as window keydown (App, then view)
  participant A as App.keydown
  participant V as TaskList/CalendarGrid.keydown
  participant S as ShortcutHelp/Popover
  U->>W: ? (no text field focused)
  W->>A: e.key === "?"
  A->>A: help = !help, preventDefault()
  A-->>S: open = true (renders Popover, focus stays put)
  W->>V: defaultPrevented → return
  U->>W: ↓
  W->>A: not an App key → return
  W->>V: select next row (panel stays open)
  U->>W: Esc
  alt a row popover (StatusMenu…) has focus
    S-->>S: that Popover's own keydown stops propagation and closes itself
    Note over A: App never sees it, the help panel stays open
  else focus on the view
    W->>A: Escape with help open → help = false, preventDefault()
    W->>V: defaultPrevented → return (filters, selection untouched)
  end
```

AC-6/AC-8: pointer and view-switch closing.
```mermaid
sequenceDiagram
  actor U as User
  participant P as Popover (window pointerdown capture)
  participant SH as ShortcutHelp
  participant A as App
  U->>P: press on the ? button
  P->>SH: inside(target) is true, not an outside press
  SH->>A: ontoggle() → help = false
  U->>P: press anywhere else
  P->>A: onclose() → help = false (the press still acts on its target)
  U->>A: L / w / m or a view tab
  A->>A: view.switchTo(mode) → $effect on view.mode → help = false
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|---|---|---|---|
| `ui/src/lib/shortcuts.ts` (+ `shortcuts.test.ts`) | UI lib (pure) | new | `shortcutsFor(mode)`: the grouped shortcuts of the list, week or month (the former footers' data, regrouped; month adds ⇧↑↓ "week"; ←→ is labelled with the mode; ? "shortcuts" in View) |
| `ui/src/lib/components/ShortcutHelp.svelte` (+ `ShortcutHelp.test.ts`) | UI component | new | The corner `?` button (`aria-label="Keyboard shortcuts"`, `aria-expanded`, `aria-haspopup="dialog"`, `title="Keyboard shortcuts (?)"`) and, while open, a `Popover` (`label="Keyboard shortcuts"`, `inside` = the button) holding the title and the groups as `<dl>`s with `kbd` key caps |
| `ui/src/App.svelte` | UI root | changed | `help` state; `?` toggles and Esc closes in `keydown`; `$effect` on `view.mode` closes; renders `<ShortcutHelp>` once inside `main` after the views; key-list comment updated |
| `ui/src/lib/components/TaskList.svelte`, `CalendarGrid.svelte` | UI views | changed | Remove `<Hints>`, `HINTS`/`hints` and the `Hint` import |
| `ui/src/lib/components/Hints.svelte` | UI component | removed | — |
| `ui/src/lib/windowfit.ts` | UI lib | changed | `MONTH_CHROME` loses the footer's height (measured in the real app at build time); comment updated |
| `ui/src/lib/components/ScrollRegion.svelte`, `App.svelte` style comment | UI | changed (comments) | No longer mention the key hints |
| `docs/design.md`, `docs/tenets.md` | docs | changed | Layout and "only the content scrolls" lose the footer and gain the corner `?`; Keys table gains `?` and Esc's first step; tenet 2 allows the shortcuts popover |
| `docs/adr/0026-shortcut-help-popover.md` | docs | new | Records the tenet 2 amendment (a non-editing, focus-less anchored popover) |
| `test/e2e/shortcut-help.spec.ts`, `test/acceptance/shortcut-help/README.md` | tests | new | AC-1..AC-9 (UI-only: every AC is e2e; README lists them) |

## Interfaces & contracts
### Corner button CSS contract
- `.help` button: `position: fixed`, `right` and `bottom` both `var(--space-corner)` (8 px, equal so the corner reads square; changed after the user found 16 px right vs 4 px bottom unbalanced), 24×24 px round, so button + offset (32 px) ≤ `--space-6` (the 32 px strip `main`'s bottom padding keeps clear). Fixed to the viewport, not to `main` (in the list `main` is a centred 720 px column; the button still sits in the window's corner). Being fixed, it takes no row in `main`'s flex column.
- Look: `--surface` fill, `--bar-shadow`, `--text-muted` glyph, `--accent` while expanded, `:focus-visible` ring like the header buttons.
- Layer: `z-index: calc(var(--z-popover) - 1)`, below its own panel and the row popovers (4) and the Notice (5).

```ts
// ui/src/lib/shortcuts.ts
import type { ViewMode } from "./view.svelte";

/** One shortcut: its key caps (pressed together, or alternatives like ↑ ↓), then what it does. */
export type Shortcut = { keys: string[]; label: string };

/** A group of shortcuts under a heading, in the order the panel shows them. */
export type ShortcutGroup = { name: "Move" | "Edit" | "Status" | "View"; items: Shortcut[] };

/** The shortcuts of view `mode`, grouped by purpose. */
export function shortcutsFor(mode: ViewMode): ShortcutGroup[];
```

```svelte
<!-- ui/src/lib/components/ShortcutHelp.svelte -->
<script lang="ts">
  let { mode, open, ontoggle, onclose }: {
    /** The view whose shortcuts the panel lists. */
    mode: ViewMode;
    /** Whether the panel is shown (App owns it). */
    open: boolean;
    /** The ? button was pressed. */
    ontoggle: () => void;
    /** Esc inside the panel or a press outside it and the button. */
    onclose: () => void;
  } = $props();
</script>
```
Contents (the data contract, from today's footers; the test writer may rely on it):

| Group | Day list | Week / month |
|---|---|---|
| Move | ↑ ↓ select · ← → day · ⌥ ↑ ↓ move · ⇥ ⇧⇥ nest · c subtasks | ↑ ↓ select · ⇧ ← → day · (month) ⇧ ↑ ↓ week · ← → week\|month · t today · ⌥ ↑ ↓ move |
| Edit | ↵ edit · ⇧ ↵ notes · l link · r reminder · ⇧ R repeat | ↵ edit · n new · l link · r reminder · ⇧ R repeat |
| Status | ␣ next status · x done · s start · ⇧ S pick status · p priority | ␣ next status · x done · ⇧ S pick status · p priority |
| View | L w m view · / filter · 3 2 1 0 filter priority · ? shortcuts | same |

DOM contract for tests: the button is `getByRole("button", { name: "Keyboard shortcuts" })`; the panel is `getByRole("dialog", { name: "Keyboard shortcuts" })`; each group is a heading text plus a `<dl>` whose `<dt>` holds the key caps and `<dd>` the label; the `<dt>`s of each column of groups share one right edge and the `<dd>`s one left edge (a key track and a label track shared by every group in the column, through CSS subgrid).

## Data model & migrations
None.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Anchored overlay: look, placement in the window, outside press, self-toggle | **Reuse** | `Popover.svelte` with `inside` (as `LinkPopover.svelte:171`) | It already flips above an anchor at the window's bottom and clamps to the right edge (`popover.ts:29-44`); it takes no focus by itself, which is exactly the non-modal behaviour |
| Esc / `?` handling outside text fields | **Extend** | `App.svelte` `keydown` (`:122-141`) | App's window listener is added before either view's (`App.svelte:176` precedes `{#if store.ready}`; each view adds its own on mount), and both views skip `defaultPrevented` keys. Esc is the first key App must take before a view; a comment at App's Esc branch records that dependency. No new listener |
| Close on view switch | **Reuse** | `$effect` on `view.mode` (as `App.svelte:111-115`) | — |
| Per-view shortcut data | **Extract** | `lib/shortcuts.ts` from `TaskList.svelte:57-76` and `CalendarGrid.svelte:219-239` | The two copies move into one pure, unit-tested module that App can read; the views stop owning it. Small (two arrays), done in the same slice as the footer's removal |
| Key caps | **Reuse** | global `kbd` style (`tokens.css:146-157`) | — |
| Toggle button with expanded state | **Reuse** pattern | header buttons' style (`App.svelte:355-368`), `aria-expanded` as `TaskRow.svelte:809-830` | — |
| Footer component | removed | `Hints.svelte` | No caller left |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| Headless core, UI is a client of the API | UI-only; nothing in core, store, API |
| Tenet 1 (in place, no modals) | The panel isn't modal: no focus trap, no backdrop, the view keeps every key and click |
| Tenet 2 (only small anchored popovers, closed with Esc) | Anchored to its own button and closed with Esc; it informs instead of editing, which the tenet's wording doesn't cover, so ADR 0026 amends it |
| Tenet 3 (keyboard parity) | `?` opens and closes it; Esc closes it |
| Tenet 7 (minimal chrome, details on demand) | The footer goes; one 24 px corner control remains |
| Tenet 9 (never wait) | Pure data and a popover; nothing async |
| Reduced motion | `Popover`'s fade uses `--motion-fast` (0 under reduced motion) |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 hidden by default, icon visible | App, ShortcutHelp, views (no footer) | e2e (list, week, month) + ShortcutHelp unit |
| AC-2 click reveals grouped, aligned list | ShortcutHelp, shortcuts.ts | e2e (list contents + alignment of `dt`) + unit (`shortcutsFor("list")`) |
| AC-3 week/month content | shortcuts.ts | unit + e2e (week and month) |
| AC-4 `?` toggles | App.keydown | e2e |
| AC-5 `?` in a text field types | App.keydown (`isTextField`) | e2e (command bar, title edit) |
| AC-6 Esc / icon / outside close; Esc does nothing else | App.keydown, Popover `inside`/outside press | e2e (Esc with an active `/` filter and priority filter, no row selected, focus off the bar: both kept; icon; outside) |
| AC-7 not modal | App.keydown order, Popover (no focus on open) | e2e (↓ moves the selection, panel stays; then click inside the panel, ↓ still moves it, Esc closes) |
| AC-8 view switch closes | App `$effect` on `view.mode` | e2e (list → week by key, week → month by tab) |
| AC-9 accessible toggle | ShortcutHelp | unit + e2e (`aria-expanded`) |

Tests that change on purpose (the footer is gone, labels clarified):
- `test/e2e/calendar.ts:37,163-166` `hints()` helper: removed (or repointed at the panel, opened first).
- `test/e2e/calendar-views.spec.ts:202-307`: `hintsAtBottom` and the `hints` entries in the fixed sets become the `?` button (still at the bottom, still fixed while content scrolls); the "short list has its key hints right below the last row" test is removed (that behaviour no longer exists).
- `test/e2e/link-click.spec.ts:876-885`, `task-statuses.spec.ts:323-327,423-431` ("⇧S status" → "⇧S pick status"), `priority.spec.ts:185-189`, `priority-filter.spec.ts:145-150,501`: open the panel, then assert its text.
- `test/e2e/markdown-notes.spec.ts:70-73` `clickElsewhere`: clicks the header's count text instead of the footer.
- Acceptance READMEs: `calendar-views/README.md:60` (AC-29), `link-ui/README.md:42` (AC-16), `task-statuses/README.md:47` (AC-20), `priority/README.md:40` (AC-15): note that the hints now live in the shortcuts panel (shortcut-help).

## Security considerations
None: no input crosses a boundary, no data is stored, the content is static strings rendered as text.

## Alternatives considered
### A · Header popover (the `?` after the view tabs) — rejected by the user in favour of the corner placement (kept A's popover look).
### B · Footer drawer (in-place expansion, no overlay) — rejected: changes the list's visible height while open and keeps a pill in the footer.
### C · Corner card as a narrow one-column sheet — rejected for the panel: least scannable (≈20 rows); its placement was kept.
### Panel state inside the header snippet — rejected: the header remounts on list↔grid switches (`App.svelte:225-284` rendered by each view), so state must live in App.
### A window capture listener for Esc — rejected: it would take Esc from an open row popover (StatusMenu etc.), which must close first.

## Risks & open points
- **Listener order.** Esc relies on App's window `keydown` running before the views' (App mounts first; views mount after `store.ready`). AC-6's e2e guards it with pinned preconditions: an active `/` filter and priority filter, **no row selected** and **focus outside any text field** (blur the bar after typing the filter), so the view's Esc would clear both filters if it ran first.
- **Focus on click.** WebKit (the Wails webview and the e2e browser) doesn't focus a button on click, so ␣/↵ after clicking `?` still reach the view. If focus did land on the button, ␣ would toggle the panel; acceptable, and covered by the e2e running in WebKit.
- **Esc with focus in a text field** belongs to the field (the bar clears its filter; the title edit cancels) and the panel stays open. The spec's AC-6 is about the view; noted here so review doesn't re-raise it.
- **The panel lists the footers' set** (spec AC-2), which never listed `h`, `t` (list), ⇧P, ⌘⌫ or ⌘Z. A fuller panel is a possible follow-up, out of this spec.
- **Month window height.** `MONTH_CHROME` included the footer; it shrinks by the measured footer height so the month doesn't get taller than it needs. Measured in the running app during build.
- ADR number **0026** claimed (highest on main and every local branch/worktree is 0025; no in-flight design claims 0026).

## Brain updates for the learn phase
The recipe and conventions name code that this feature removes; the learn phase updates them: architecture.md:76 recipe step (e) and conventions.md:51, :56, :117 point at `shortcutsFor` (`ui/src/lib/shortcuts.ts`) instead of `HINTS`/`Hints` ("a new key updates `docs/design.md` Keys and `shortcutsFor` together"); abstractions.md:138's `Hints` row becomes `shortcuts.ts` + `ShortcutHelp`; conventions.md:52 Esc gets a third, first owner (App closes the shortcuts panel); conventions.md:68 "Popover keys" gets the informational-popover exception.

## Proposed ADRs
- `docs/adr/0026-shortcut-help-popover.md`: the key hints move from an always-visible footer into a popover anchored to a corner `?` button. It is the first overlay that informs rather than edits and the first that never takes focus (non-modal: the view keeps every key). It is the recorded exception to conventions' "Popover keys" (no controls, so it stops no keys). Amends tenet 2's wording: "small popovers anchored to the thing they edit, or to the control that shows them (the shortcuts), closed with Esc".
