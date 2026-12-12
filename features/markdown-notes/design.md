# Design: Support Markdown in task notes
Spec: ./spec.md · Exemplar feature: dependencies (#27): a pure `links.ts` plus a presentational
`TaskLinks.svelte` in the expanded row. The runtime seam imitates `windowfit.ts` (`FitWindow`).
Visual option: **C · Margin rule** (prototype `design-options.html`, chosen by the user on 2026-12-05).

## Overview
This feature is UI only. The API, protos, core and SQLite schema do not change, and notes stay plain text (tenet 13).

An expanded row shows its notes in one of two modes in the same place. **Rendered** is a new
`NotesView` component. **Editing** is today's textarea. `TaskRow` owns the mode.

- **Rendering** is a pure module, `markdown.ts`. It turns notes into a `DocumentFragment` built
  node by node from markdown-it's token stream (`createElement` and `textContent`, never
  `innerHTML` or `{@html}`). The element allowlist therefore holds by construction, and no
  HTML string is ever parsed.
- **Checkbox clicks** become a source rewrite (`toggleTask`), sent as one notes update with no edit session.
- **Links** go through one seam, `openurl.ts`, to `Browser.OpenURL` from `@wailsio/runtime`. That
  is the first use of the runtime beyond window calls, so it gets an ADR. The app's webview never navigates.
- **Never wait:** only rows that are expanded and not being edited mount `NotesView`, so collapsed
  rows never parse. markdown-it was measured in WebKit at 3 ms for 10k characters and 35 ms
  for 100k (parse, DOM and layout), inside both budgets.

## Diagrams

Placement. Everything lives in the UI layer, plus a docs and ADR change. The core, store and API are untouched.
```mermaid
flowchart LR
  classDef new fill:#f2541b,stroke:#f2541b,color:#fff
  classDef changed fill:#fff,stroke:#f2541b,stroke-dasharray:4 3,color:#18181b
  classDef existing fill:#e4e4e7,stroke:#a1a1aa,color:#18181b
  subgraph UI["ui/ (Svelte)"]
    TL["TaskList / CalendarGrid / DayCell"]:::existing
    TR["TaskRow.svelte"]:::changed
    NV["NotesView.svelte"]:::new
    MD["markdown.ts<br/>renderNotes · toggleTask · hasNotes"]:::new
    OU["openurl.ts<br/>openExternal · setOpener · linkTarget"]:::new
    ACT["actions.ts saveNotes(session?)"]:::changed
    APP["App.svelte (setOpener(Browser))"]:::changed
    ST["TaskStore.update"]:::existing
    TOK["tokens.css (--font-mono)"]:::changed
  end
  subgraph Ext["third party"]
    MI["markdown-it 14.3.3"]:::new
    RT["@wailsio/runtime Browser"]:::existing
  end
  subgraph Shell["Wails shell (Go)"]
    WR["/wails/runtime → open(1)"]:::existing
  end
  TL --> TR
  TR --> NV
  NV --> MD
  TR --> MD
  MD --> MI
  MD --> OU
  TR --> OU
  APP --> OU
  APP --> RT
  OU -. "installed opener" .-> RT
  RT -- "POST /wails/runtime" --> WR
  TR -- "onnotes (prop)" --> TL
  TL --> ACT --> ST
  NV -.styles.-> TOK
```
Legend: solid orange = new, dashed orange = changed, grey = existing and unchanged.

Interfaces and their implementations.
```mermaid
classDiagram
  class UrlOpener {
    <<interface>>
    +OpenURL(url: string) Promise~void~
  }
  class Browser {
    <<@wailsio/runtime>>
    +OpenURL(url) Promise~void~
  }
  class FakeOpener {
    <<test>>
    +urls: string[]
    +OpenURL(url) Promise~void~
  }
  class openurl_ts {
    +linkTarget(href: string) string | null
    +setOpener(opener: UrlOpener) void
    +openExternal(url: string) Promise~void~
  }
  class markdown_ts {
    +renderNotes(src: string, doc?: Document) DocumentFragment
    +toggleTask(src: string, line: number) string
    +hasNotes(src: string) boolean
    +NOTES_TAGS: ReadonlySet~string~
  }
  class NotesView {
    <<Svelte component>>
    +notes: string
    +focus: boolean
    +onstartedit() void
    +onclose() void
    +ontick(line: number) void
    +onopen(url: string) void
    +onfocused() void
  }
  class TaskRow {
    <<Svelte component>>
    -notesEditing: boolean
    -notesFocus: boolean
  }
  Browser ..|> UrlOpener
  FakeOpener ..|> UrlOpener
  openurl_ts --> UrlOpener
  markdown_ts --> openurl_ts : linkTarget
  NotesView --> markdown_ts : renderNotes
  TaskRow --> NotesView
  TaskRow --> openurl_ts : onopen
  TaskRow --> markdown_ts : toggleTask, hasNotes
```

Interaction: expand, edit, leave (AC-1, AC-3 to AC-6). The failure path is a save that rolls back.
```mermaid
sequenceDiagram
  actor U as User
  participant TL as TaskList / CalendarGrid
  participant TR as TaskRow
  participant NV as NotesView
  participant ST as TaskStore
  U->>TL: Shift+Enter on the selected row
  TL->>TR: expanded = true
  alt hasNotes(task.notes)
    TR->>NV: mount with notes and focus true (set by effect.pre on expanded)
    NV->>NV: renderNotes(notes) then replaceChildren, root focus, onfocused
    U->>NV: Enter without modifiers (or a click outside links and checkboxes, with no selection)
    NV->>TR: onstartedit()
    TR->>TR: notesEditing = true, notesFocus = true → textarea mounts, focused, new session
  else blank notes
    TR->>TR: textarea mounts, focused (as today)
  end
  U->>TR: types (saved 300 ms after typing stops, as today)
  alt Esc
    TR->>ST: saveNotes(text, session)
    TR->>NV: notesEditing = false, notesFocus = true, so it mounts focused
  else the field loses focus while the window is focused
    TR->>ST: saveNotes(text, session)
    TR->>NV: notesEditing = false → mount without focus
  end
  ST-->>TR: optimistic task.notes, so NotesView re-renders
  alt the update fails
    ST-->>TR: rollback + notice, so NotesView re-renders the old notes
  end
```

Interaction: a link click, and a denied or failed open (AC-8, AC-9).
```mermaid
sequenceDiagram
  actor U as User
  participant NV as NotesView
  participant TR as TaskRow
  participant OU as openurl.ts
  participant RT as runtime Browser
  participant W as Wails (Go)
  U->>NV: click an a[href] (also Cmd+click, middle click, Enter)
  NV->>NV: preventDefault (the webview never navigates)
  NV->>TR: onopen(href)
  TR->>OU: openExternal(href)
  alt linkTarget(href) is null (denied: cannot happen for rendered links, checked again), or no opener installed
    OU-->>TR: return (nothing is opened)
  else allowed
    OU->>RT: opener.OpenURL(url) (Browser, installed by App.svelte)
    RT->>W: POST /wails/runtime {object 9, method 0, args {url}}
    alt Wails accepts
      W->>W: open(1) url → default handler
    else rejected (Wails URL check, or no runtime in e2e/plain browser)
      RT-->>OU: reject
      OU->>OU: errors.warn (logged, no UI)
    end
  end
```

Interaction: a task-list toggle and its undo (AC-11).
```mermaid
sequenceDiagram
  actor U as User
  participant NV as NotesView
  participant TR as TaskRow
  participant ST as TaskStore
  participant C as Core (UpdateTask, undo)
  U->>NV: click input[data-line=n]
  NV->>NV: preventDefault (the DOM re-renders from the source)
  NV->>TR: ontick(n)
  TR->>TR: next = toggleTask(task.notes, n)
  TR->>ST: onnotes(next) with no session via TaskList/DayCell and actions.saveNotes, never merges
  ST->>C: UpdateTask(notes, mask notes)
  ST-->>NV: optimistic notes, so the checkbox re-renders checked
  U->>ST: Cmd+Z
  ST->>C: Undo, so the previous notes come back and re-render
```

Notes mode in an expanded row.
```mermaid
stateDiagram-v2
  [*] --> Collapsed
  Collapsed --> Rendered: expand and hasNotes
  Collapsed --> Editing: expand and blank
  Rendered --> Editing: Enter (no modifiers), or a click (not a link, checkbox or selection)
  Editing --> Editing: typing (latched by focus, even if the store's notes become non-blank)
  Editing --> Rendered: Esc or field blur (window focused), notes not blank
  Editing --> Editing: blur with blank notes (the empty field stays)
  Editing --> Collapsed: Esc with blank notes (as today)
  Rendered --> Collapsed: Esc, Shift+Enter or the disclosure
  Editing --> Collapsed: the disclosure
```

## Components & placement
| Component | Layer/module | New/changed | Responsibility |
|-----------|--------------|-------------|----------------|
| `ui/src/lib/markdown.ts` (+ `markdown.test.ts`) | UI lib (pure) | new | One lazily created markdown-it instance (`html:false`, `linkify:true`, `typographer:false`). `renderNotes` walks the tokens into DOM nodes of `NOTES_TAGS` only, using `linkTarget` from `openurl.ts`. `toggleTask` rewrites `[ ]`/`[x]` on one source line. `hasNotes` = not blank. |
| `ui/src/lib/openurl.ts` (+ `openurl.test.ts`) | UI lib (shell seam, **type-only** runtime import like `windowfit.ts`) | new | `UrlOpener` (typed from the runtime's `Browser`). `linkTarget` is the scheme policy, owned here because it decides what may be opened. `setOpener(o)` is installed once by `App.svelte`, and the default is none. `openExternal(url)` re-checks `linkTarget`, calls `opener.OpenURL`, and turns a rejection into `errors.warn` (never `report`). With no opener installed it does nothing. |
| `ui/src/App.svelte` | UI root | changed | `import { Browser, Window } from "@wailsio/runtime"`, then `setOpener(Browser)` at startup. App stays the only importer of runtime **values**. |
| `ui/src/lib/actions.ts` | UI lib | changed | `saveNotes(t, text, session?: string)`, doc: "no session = its own undo step". |
| `ui/src/lib/components/NotesView.svelte` (+ `NotesView.test.ts`) | UI component | new | The rendered notes: `role="group"`, `aria-label="Notes"`, `tabindex="-1"`. Renders via an attachment keyed on `notes`. Click, key, focus and selection rules (below). Option C styles. |
| `ui/src/lib/components/TaskRow.svelte` (+ test) | UI component | changed | Mode state (`notesEditing` latched by focus, `notesFocus`). Mounts `NotesView` or the textarea inside a `.notes` wrapper that draws the margin rule. Esc and blur rules. Roving-focus guard. Text selection (`canDrag`, `notesPointer`). Wires `ontick`, `onopen`, `onstartedit`, `onclose` and `onfocused`. `onnotes` gains `session?`. |
| `TaskList.svelte`, `DayCell.svelte` | UI | changed (types only) | Their `onnotes` lambdas pass `session?` through to `actions.saveNotes`. |
| `ui/src/styles/tokens.css` | UI tokens | changed | Adds `--font-mono` (the stack now inline in `kbd`). `kbd` uses it. |
| `ui/package.json`, lockfile | UI deps | changed | `"markdown-it": "14.3.3"` (dependency, exact), `"@types/markdown-it": "14.2.0"` (dev). Installed with `npm install --before=2026-11-28`. |
| `TaskList.svelte`, `CalendarGrid.svelte`, App keys | UI | unchanged behaviour | Their window key handlers already skip events with `defaultPrevented`. `NotesView` claims Enter, Shift+Enter and Esc itself (see Keys). |
| `docs/design.md` | docs | changed | A "Notes" paragraph (rendering, option C, mode keys), and the grid key table's Esc and Enter rows. |
| `docs/architecture.md`, `docs/adr/0023-markdown-notes-and-external-links.md` | docs | changed/new | `docs/architecture.md` doesn't state a UI runtime rule today, so this **adds** one: the UI uses the Wails runtime only for shell concerns (the window and opening URLs). Runtime values are imported only by `App.svelte`, and lib seams (`windowfit.ts`, `openurl.ts`) import types only. It also adds a seams-table row: "UI → OS URL handler · `UrlOpener` · runtime `Browser.OpenURL` · e.g. `window.open` in a web shell". ADR 0023 amends ADR 0001's "only the window shell" and records the rendering policy. |
| `test/e2e/markdown-notes.spec.ts`, `markdown-notes-perf.spec.ts`, plus `notes.spec.ts`, `keyboard.spec.ts`, `command.spec.ts` | e2e | new/changed | ACs in WebKit. Existing notes flows move to expand → Enter → type. |
| `test/acceptance/markdown-notes/README.md` | docs/tests | new | The AC → where-tested table (calendar-views precedent: a UI feature, no API tests). |

### Rendering rules (`renderNotes`)
| markdown-it token | DOM | Notes |
|---|---|---|
| `paragraph`, `heading` (h1–h6), `blockquote`, `bullet_list`, `ordered_list` (`start` attr only), `list_item`, `hr`, `table`/`thead`/`tbody`/`tr`/`th`/`td` (no wrapper element: the `table` itself is `display:block; overflow-x:auto; max-width:100%`), `code_block`/`fence` → `pre>code`, `code_inline`, `strong`, `em`, `s`, `softbreak` (text `\n`, CSS keeps it a space), `hardbreak` → `br` | the element | Table alignment `style` → class `align-left\|center\|right`. A fence's info string is dropped (no highlighting). Tight-list paragraphs (`hidden`) add no `p`. |
| `link_open`/`link_close` | `a href=linkTarget(href)` if allowed, else `span.dead` | Denied links keep their text, not clickable (AC-9). `draggable="false"` on `a`. No `title`, `target` or `rel`. Links stay in the Tab order (they are not inputs, so row keys still bubble, and Enter opens them). |
| `image` | `a` (or `span.dead`) whose text is the alt text, or the src when the alt is empty | Nothing is fetched (AC-12). |
| `text`, `html_inline`, `html_block`, `text_special`, `entity` | `Text` node | With `html:false` raw HTML arrives as text. Any token type the walker doesn't know becomes its `content` as text (fail closed). |
| task item (`list_item_open` whose first inline text starts `[ ]`/`[x]` plus a space or tab) | `li.task(.done)` > `input type=checkbox class=tick data-line=n aria-label="Done" tabindex=-1` + `span` | `n = list_item_open.map[0]`. Only `type`, `checked`, `class`, `data-line`, `aria-label` and `tabindex` are set. `tabindex=-1` follows the row model (every TaskRow control is `-1`). A focused checkbox would count as a text field for `isTextField` and swallow the row keys. Keyboard users toggle by editing the raw text. |

`NOTES_TAGS` = `p h1 h2 h3 h4 h5 h6 blockquote ul ol li hr table thead tbody tr th td pre code strong em s br a span input` (no `div`). The unit test walks rendered trees from hostile inputs and asserts that every element is in that set, that no attribute starts with `on` and no `style` attribute exists, and that every `href` satisfies `linkTarget` (AC-14).

**`linkTarget(href)`** (in `openurl.ts`): trims the target and parses it with `new URL()`. It returns null when parsing fails, when the target is relative or has no scheme (it must match `^[a-z][a-z0-9+.-]*:`), or when the scheme is `javascript:`, `vbscript:`, `data:`, `file:` or `blob:` (case-insensitive). Otherwise it returns `URL.href` (normalised and percent-encoded). A linkify fuzzy `www.` link becomes `https://` (linkify defaults to http). The markdown-it `validateLink` hook returns true, so every link is parsed and the policy is applied in one place, at render.

**`toggleTask(src, line)`**: splits on `/\r\n?|\n/` (markdown-it's own line numbering) and matches `^([ \t>]*(?:[-+*]|\d{1,9}[.)])[ \t]+\[)([ xX])\]` on that line. It flips `' '` → `x` and `x`/`X` → `' '`, then joins with the original separators (newline style kept). A line that no longer matches returns `src` unchanged (no-op). Unit-tested on nested items, ordered items, items in blockquotes, duplicate lines, CRLF, and a `[x]: url` reference definition (not a task).

### NotesView behaviour
- **Render:** `{@attach}` keyed on `notes` calls `node.replaceChildren(renderNotes(notes))`. It runs on mount and whenever `task.notes` changes: remote updates, undo, a toggle (AC-16). If `document.activeElement` was inside the view before the replace and isn't afterwards, focus goes back to the root.
- **Focus:** an `$effect` tracks `focus`. When it is true, it calls `root.focus()` and then `onfocused()`, so TaskRow clears the flag. Because the effect tracks the prop rather than reading it only at mount, the flag works whether it was set before or after mount. There is no focus ring, per docs/design.md.
- **Click:**
  - Inside `a`: `preventDefault`, then `onopen(a.href)`. The same goes for `auxclick` (middle click) and for modifier clicks.
  - On `input.tick`: `preventDefault`, then `ontick(+data-line)`. The re-render shows the new state.
  - Otherwise: if `getSelection()` is non-collapsed and inside the view, do nothing (AC-18). Else call `onstartedit()`.
- **Keys** (handled on the root, so they run before the `<svelte:window>` handlers, which skip `defaultPrevented` events):
  - From anywhere inside the view, Esc or Shift+Enter → `onclose()`, with `preventDefault`.
  - On the root itself, Enter **without modifiers** → `onstartedit()`, with `preventDefault`.
  - On a focused link, Enter and Space get `stopPropagation` only, so native activation fires the click path and TaskList's Space and Enter never run.
  - Every other key bubbles, so row keys (j/k, x, p, ⌘Z, …) act as if the row had focus.
- **Text selection inside a draggable row:** the root sets `-webkit-user-drag: none` and `user-select: text`. On `pointerdown` inside the root it calls `onpointer(true)`. It then registers `pointerup` and `pointercancel` on `window` with `{ once: true }`, and those call `onpointer(false)`. TaskRow keeps the result in `notesPointer` for `canDrag`. Only an expanded row ever registers these listeners.

### TaskRow changes
- **Mode, latched by focus (not derived while typing):** `notesEditing = $state(false)`. The textarea's `onfocus` sets `notesEditing = true` (where the session starts today). `showField = notesEditing || !hasNotes(task.notes)`. While the field has focus, a debounced save or a remote change that makes the notes non-blank can't swap the field out. `notesEditing` resets on collapse.
- **Focus flag:** `notesFocus = $state(false)`. It is set to true:
  - (a) in an `$effect.pre` that sees `expanded` go from false to true (tracked with a plain `let wasExpanded`). It is declared before the markup, so the control that mounts in the same flush sees it;
  - (b) in `onstartedit`, which also sets `notesEditing = true`;
  - (c) on Esc from a non-blank field.

  It is cleared only by the control that took focus: `NotesView`'s `onfocused`, or the textarea's focus attachment right after `focus()`. It is **not** cleared on blur. The textarea attachment focuses only when `notesFocus` is true, which replaces today's unconditional focus on mount.
- **Markup inside `{#if expanded}`:** `<div class="notes" class:editing={showField}>`. When `showField`, the existing textarea (same props, `aria-label="Notes"`, monospace per option C). Otherwise `<NotesView notes={task.notes} focus={notesFocus} …/>`. `<TaskLinks>` stays after the wrapper.
- **Blur:** `saveNotes()`, `session = null`, then, **only if `document.hasFocus()`**, `notesEditing = false`. Switching apps mid-edit keeps the field open, and saving is unchanged. If the text is blank, `showField` keeps the empty field (AC-7).
- `notesKeydown` Esc: when `hasNotes(notes)`, call `saveNotes()`, set `notesEditing = false` and `notesFocus = true`, and `preventDefault`. Otherwise today's path: `row.focus(); onexpand()` (collapse).
- **`onclose`** (NotesView Esc or Shift+Enter) = `row.focus(); onexpand()`. This mirrors today's Esc path, so the selected row keeps keyboard focus after the view unmounts (AC-6).
- **`ontick(line)`** calls `onnotes(toggleTask(task.notes, line))` with **no session**, so the update is its own undo step (core `history.merges` and `UndoMirror.#merges` need an equal non-empty session). `onnotes` becomes `(text, session?: string)`, the TaskList and DayCell lambdas pass it through, and `RowActions.saveNotes(t, text, session?: string)` changes to accept it.
- `onopen(url)` calls `void openExternal(url)`.
- Roving-focus guard (TaskRow :191-198): it also returns early when `document.activeElement` is inside the row's `.notes` wrapper. A remote reorder or re-selection then never steals focus from the rendered notes or their links.
- `canDrag`: `!editing && !isTextField(document.activeElement) && !notesPointer`.

### Option C styles (component-scoped, tokens only)
- **Tables:** the `table` itself scrolls (`display:block; overflow-x:auto; max-width:100%`), so no wrapper element is needed.
- **Wrapper `.notes`:** keeps today's indent (`calc(17px + var(--space-3))`; compact rows `calc(17px + 6px)`). A `::before` rule 1.5px wide (`--glyph-stroke`) sits at the check's centre line, in `--separator`, and turns `--accent` under `.editing` (transition `--motion-fast`).
- **Body text:** `--text-sm`, `--line`, `--text`. Paragraph and list gaps `--space-2`. Lists indent 18px.
- **Headings (all levels):** the app header's label style (`--text-sm`, 600, uppercase, letter-spacing 0.06em), in `--text-muted`, with `--space-3` above.
- **Links:** `--text`, underlined in `--text-faint`, turning `--accent` on hover. Denied links (`.dead`) are `--text-muted`.
- **Code:** inline code and `pre` use `--font-mono` at 0.92em on `--surface-hover`, radius 4px / `--radius`. `pre` scrolls horizontally (`overflow-x: auto`), and so does `table` (see above), so neither ever widens the row (AC-17). The notes root has `min-width: 0` and `overflow-wrap: anywhere` for prose.
- **Blockquote:** 2px `--separator` left border, `--text-muted`. **hr:** `--separator`.
- **Task checks:** `--glyph` (14px) square, `--glyph-stroke` border in `--text-faint`, radius 4.5px. Checked: `--done-check` fill with a `--surface` tick. The text of a done item is struck through in `--text-faint`.
- **Editing:** the textarea switches to `--font-mono` at 12px.
- **Motion:** a 120 ms opacity fade on swap, and the rule's colour transition. Both are 0 under reduced motion, through the tokens.

## Interfaces & contracts
```ts
// ui/src/lib/markdown.ts
/** Elements renderNotes may create (AC-14). */
export const NOTES_TAGS: ReadonlySet<string>;
/** True when the notes have something to render (not empty or whitespace only). */
export function hasNotes(src: string): boolean;
/** Renders notes as sanitized DOM nodes (no HTML parsing). Task checkboxes carry data-line. */
export function renderNotes(src: string, doc?: Document): DocumentFragment;
/** Flips the task-list checkbox on source line `line` (0-based); src unchanged if none. */
export function toggleTask(src: string, line: number): string;

// ui/src/lib/openurl.ts  (imports only `type { Browser }` from @wailsio/runtime)
/** The runtime call used to open URLs (`Browser` from @wailsio/runtime, installed by App). */
export type UrlOpener = Pick<typeof Browser, "OpenURL">; // { OpenURL(url: string): Promise<void> }
/** The URL a notes link may open, or null when it must render as plain text (AC-9). */
export function linkTarget(href: string): string | null;
/** Installs the shell's opener (App.svelte: setOpener(Browser)); null uninstalls (tests). */
export function setOpener(opener: UrlOpener | null): void;
/** Opens an allowed URL in its default handler; failures are logged, never shown. No opener: no-op. */
export function openExternal(url: string): Promise<void>;

// ui/src/lib/components/NotesView.svelte (props)
interface Props {
  notes: string;
  /** Take keyboard focus (now, or as soon as mounted); call onfocused once done. */
  focus: boolean;
  onfocused: () => void;
  onstartedit: () => void;
  onclose: () => void;
  ontick: (line: number) => void;
  onopen: (url: string) => void;
  onpointer: (down: boolean) => void;
}

// TaskRow.svelte: onnotes gains an optional session
onnotes: (text: string, session?: string) => void;
// ui/src/lib/actions.ts (RowActions)
saveNotes(t: Task, text: string, session?: string): void;
```

## Data model & migrations
None. Notes stay plain text: `tasks.notes`, at most 100,000 code points. The UI `maxlength`
(UTF-16) is unchanged.

## Reuse analysis
| Capability | Choice | Abstraction & location | Justification |
|---|---|---|---|
| Markdown parsing (CommonMark plus GFM tables, strikethrough, linkify) | **New dep** | `markdown-it` 14.3.3 | Escapes raw HTML (`html:false`), gives source line maps for tasks, 7 small deps, 5 ms parse at 100k. marked has no HTML escaping and no positions. micromark/mdast takes 66 ms at 100k and pulls 59 packages. |
| Sanitizing | **New** (by construction) | `renderNotes` token walker | DOMPurify (3.5.0) would add 13 KB gz and about 20 ms at 100k, which breaks the 50 ms budget. Building nodes ourselves enforces the allowlist and never parses HTML. |
| Saving notes | **Reuse** | `actions.saveNotes` → `TaskStore.update(id,{notes},session?)` | Optimistic, rolls back, sends `edit_session`. A missing session means a separate undo step (core `history.merges`). |
| Undo of a toggle | **Reuse** | core undo + `UndoMirror` | One `UpdateTask` is one step, with no new code. |
| Runtime seam | **Extend the pattern** | `openurl.ts` like `windowfit.ts` (`FitWindow`) | A type-only runtime import, with the value injected by `App.svelte` (`setOpener(Browser)`, as with `new WindowFit(Window)`). Tests use a fake, and errors are swallowed into `errors.warn`. Unit tests never load the runtime module, which has import side effects. |
| Error logging | **Reuse** | `errors.warn` (`errors.svelte.ts:60`) | Logged and not shown. `report` would trip the e2e `noErrors` fixture and show the error panel. |
| Text-field key guard | **Reuse** | `isTextField`, `defaultPrevented` checks in the window handlers | `NotesView` claims its keys with `preventDefault`, so no change is needed in TaskList, CalendarGrid or App. |
| Header label style | **Reuse (values)** | `App.svelte` `h1` (uppercase 0.06em) | The headings match the date header, as in option C. |
| Mono font stack | **Extract** (small) | `--font-mono` in `tokens.css`, used by `kbd` and notes | The stack exists inline once (`kbd`). Notes would add a second and a third copy (code and the editing field). |
| Hints | **Reuse** | `Hints`, `⇧↵ notes` | No new footer hint: Enter and Esc in notes are discoverable in place and documented in docs/design.md. |
| Pending extraction duties in the area | — | conventions "Do NOT imitate" | Only the test clock extraction is listed. This feature adds no test clock. |

## Architecture compliance
| Rule | How this design honors it |
|---|---|
| The UI reaches the core only through the generated client (`client.ts`) | Saves go through `TaskStore.update`, as today. No new RPC. |
| The Wails runtime is used only for window concerns (brain `architecture.md`; ADR 0001 "only the window shell") | **Amended by ADR 0023**: the shell's concerns are window calls **and opening URLs**. Runtime **values** are imported only by `App.svelte`, and `windowfit.ts` and `openurl.ts` import types only. App data never goes through Wails bindings. `docs/architecture.md` gains this rule explicitly (it was implicit). |
| Plain types at boundaries, an interface only at a plausible seam | `UrlOpener` is the shell seam (the real runtime, a test fake, and a future non-Wails shell). `markdown.ts` is plain functions. |
| Tokens only, no raw values (`docs/design.md`) | Every colour, space and type size comes from a token. The new `--font-mono` replaces the one inline stack. The only raw lengths are the existing indent formula, the 18px list indent and the 4.5px check radius, which mirror TaskRow's existing literals (17px check, 5px radius). |
| Tenets 1, 2, 7 and 9 | Rendering and editing swap in place. There are no overlays and no toolbar. Collapsed rows render nothing. Measured inside the budgets. |
| Every source file has a license header; `make check` keeps a clean tree | New TS, Svelte and spec files get the header via `make license`. The lockfile is committed. |

## AC → component map
| AC | Components | Test level |
|---|---|---|
| AC-1 Rendered on expand | TaskRow (`$effect.pre` focus flag), NotesView, markdown | e2e `markdown-notes.spec.ts`, unit `NotesView.test.ts`, `TaskRow.test.ts` (keyboard expand → rendered notes focused) |
| AC-2 Supported syntax | markdown `renderNotes` | unit `markdown.test.ts` (each element), e2e smoke |
| AC-3 Click to edit | NotesView click → TaskRow | e2e + unit |
| AC-4 Enter to edit | NotesView keys | e2e + unit |
| AC-5 Leaving renders and saves | TaskRow blur | e2e (API read-back via `rpc`) |
| AC-6 Esc while editing | TaskRow `notesKeydown`, NotesView Esc → `onclose` | e2e (list and grid), unit (Esc → rendered notes focused; second Esc → `document.activeElement` is the row) |
| AC-7 Empty notes edit directly | TaskRow `hasNotes`/`showField`, focus latch | e2e + unit `TaskRow.test.ts` (blank expand → field focused; type, advance 300 ms → field still mounted and focused) |
| AC-8 Links open outside | NotesView → openurl → runtime | e2e (`page.route("**/wails/runtime")` captures `{object:9,method:0,args:{url}}`, `page.url()` unchanged), unit `openurl.test.ts` (fake opener), real-app human check |
| AC-9 Allowed and denied targets | `linkTarget`, render | unit (table), e2e (no `a` for denied ones) |
| AC-10 Autolinks | markdown linkify + https for `www.` | unit + e2e |
| AC-11 Task-list toggle | NotesView → `toggleTask` → TaskRow `onnotes` → store | unit (`toggleTask` table), e2e (API read-back, ⌘Z) |
| AC-12 Images never load | render `image` → `a` | unit, e2e (`page.on("request")` sees no request to the image) |
| AC-13 Raw HTML literal | markdown `html:false` + walker | unit, e2e (`window.__x`/`__y` undefined) |
| AC-14 Sanitized output | `NOTES_TAGS` walker | unit (tree walk over hostile fixtures) |
| AC-15 Calendar cells | DayCell → TaskRow (unchanged wiring), NotesView Esc before the grid chain | e2e week and month |
| AC-16 Remote change | NotesView attachment keyed on `notes` | e2e (update through the API under a seed client), unit |
| AC-17 Layout containment | NotesView CSS | e2e (bounding boxes of row, cell and pre/table scroll) |
| AC-18 Selecting stays rendered | NotesView click guard, `user-drag`, `canDrag` | e2e (mouse drag, then `getSelection()`, no field, no drag indicator) |
| AC-19 Tokens light/dark | NotesView CSS | e2e (`emulateMedia({colorScheme})`, computed colours differ and match token values), UI review |
| AC-20 Never wait | render only when mounted | unit timing guard (`markdown.test.ts`, like `order.test.ts:291`: parse+DOM in jsdom with a generous bound), e2e `@perf` in WebKit (expand to first frame < 16 ms at 10k, < 50 ms at 100k), plus "no `NotesView` in collapsed rows" (unit) |

## Security considerations
- **No HTML parsing.** `html:false` escapes raw HTML into text, and the walker only creates
  `NOTES_TAGS` with fixed attributes. Text always goes through `textContent`. There is no
  `innerHTML`, `{@html}` or `DOMParser`. An unknown token type becomes text (fail closed).
- **Links.** The allowlist logic (`linkTarget` in `openurl.ts`: absolute scheme, minus javascript/vbscript/data/file/blob) runs
  at render and again in `openExternal`. Wails validates again on the Go side
  (`ValidateAndSanitizeURL`: control characters and shell metacharacters, http(s) needs a host)
  and runs `open(1)` with an argument vector, not a shell.
- **Allowing app schemes** (`slack://`, `obsidian://`) is the user's settled choice. It is broader than the global learning
  "only https" (patch-service). The residual risk is that a pasted note can hand a crafted URL to
  any registered app handler, after a click. This is accepted. It is recorded in the ADR and the learnings inbox.
- **No network.** Images become links, so nothing is fetched. There are no iframes, objects or forms (only checkboxes, with no `name`).
- **Navigation.** Every activation of a link calls `preventDefault`. Because Wails v3 on macOS has
  no navigation policy, a missed path would navigate the app's own webview, so e2e asserts
  `page.url()` after click, Cmd+click and Enter.
- **Supply chain.** markdown-it 14.3.3 (2026-10-16) and its 6 transitive deps all predate the
  7-day cutoff. It is pinned exactly and installed with `--before=2026-11-28`.

## Alternatives considered
### marked: rejected
It passes raw HTML through and has no source positions, so it would need a sanitizer and position bookkeeping for the task toggle.
### micromark / mdast (+ gfm): rejected
It is the most spec-exact, but it took 66 ms at 100k in WebKit (budget 50) and pulls 59 packages. micromark's own HTML output hard-codes a link allowlist that would drop `slack://`.
### markdown-it HTML string + DOMPurify + `{@html}`: rejected
It measured 56 ms at 100k, it is a second dependency, and it relies on sanitizing a string we produced ourselves. The token walker is smaller and safe by construction.
### Intercept navigation in Go (a WKNavigationDelegate policy in `main.go`): rejected
Wails v3.1 has no navigation-policy option. Patching the darwin delegate means forking the shell, and the e2e browser couldn't exercise it.
### `window.open` / `target=_blank`: rejected
In WKWebView under Wails, `window.open` does nothing (there is no UI delegate). The runtime call is the only working path.
### A Wails bound Go service for opening URLs: rejected
ADR 0001 keeps the app API off Wails bindings, and the runtime already exposes `Browser.OpenURL`.
### Esc on an empty field also stays expanded: rejected
There is nothing to render. Keeping today's collapse keeps `command.spec.ts`'s Esc chain and the "Esc closes empty notes" habit. This is settled in design.

## Risks & open points
1. **Text selection inside the draggable `li` (AC-18), WebKit.** The design uses `-webkit-user-drag:none` and `user-select:text` on the notes plus the `canDrag` guard. Pragmatic notes that WebKit may refuse selection inside a draggable. Slice 1 ships the AC-18 e2e first as a spike. **Fallback:** attach `draggableTask` to the row's `.line` instead of the `li` (the drop targets stay on the `li`), which keeps the notes outside the drag source. That would be a deviation reported to the conductor.
2. **Wails rejects URLs containing `;`, `|`, `` ` ``, `$`, `\`, `<`, `>` or a space** even after `URL.href` normalisation (`;` and `$` survive). Such a click does nothing and is logged. Accepted for now (spec edge case "can't open: nothing happens"). Percent-encoding `;` and `$` would change some URLs' meaning.
3. **The sibling feature `notes-icon-opens`** (design phase) makes the "Has notes" glyph expand the notes "with the caret in them". With this feature, expanding non-blank notes shows them rendered. Whichever merges second adapts. The glyph should follow `expand` (rendered when non-blank). The conductor flags this to that feature's session.
4. **ADR number:** main has 0020, swipe-navigation claims 0021, and subtasks must renumber its 0019 (likely to 0022). This design takes **0023**, and the docs slice re-checks every branch and worktree before writing it.
5. **Existing e2e tests change:** `notes.spec.ts:35,69` (reload, then disclosure, now renders: assert on the rendered text or press Enter), `keyboard.spec.ts:106` (the comment and the Esc step), `command.spec.ts:50` (Esc on typed notes now renders; `:81` uses empty notes, so its Esc chain is unchanged). Each is updated in the slice that changes the behaviour.
6. **Keyboard reach of task checkboxes:** the checkboxes are `tabindex=-1` (ARCH-7), so a keyboard user toggles an item by editing the raw text (Enter, then edit `[ ]`). Links remain Tab stops. Making checkboxes reachable would mean narrowing the shared `isTextField`, which is out of scope.
7. **Merge conflicts:** swipe-navigation touches the TaskList and CalendarGrid key regions and `fixtures.ts`. This design changes no key handling there (NotesView claims its own keys). It changes only the `onnotes` lambda types in TaskList and DayCell. The AC-8 route helper lives in the new spec file.

## Proposed ADRs
- **0023 Markdown notes and external links.** Notes are CommonMark+GFM rendered client-side from
  plain stored text by a token-to-DOM walker (no HTML parsing, element allowlist). Raw HTML stays literal,
  images become links, and links open through `Browser.OpenURL` behind `UrlOpener`. Amends ADR 0001: the shell's
  concerns are the window **and opening URLs**. Runtime values are imported only by `App.svelte`, and lib seams
  (`windowfit.ts`, `openurl.ts`) import types only. The link scheme policy denies javascript, vbscript,
  data, file and blob, and relative links. Written to `docs/adr/` in the build's docs slice (repo convention; `BRAIN/decisions/` is not used).
