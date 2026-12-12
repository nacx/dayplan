# Plan: Support Markdown in task notes
Branch: markdown-notes · Worktree: /Users/nacx/src/git-worktrees/dayplan-markdown-notes

Everything is UI-side. There are no proto, core or store changes, so there are no `test/acceptance` Go tests.
The test writer writes the spec's ACs as **e2e** tests (`test/e2e/markdown-notes.spec.ts`,
`markdown-notes-perf.spec.ts` tagged `@perf`) after slice 0. The folder
`test/acceptance/markdown-notes/README.md` holds the AC → where-tested table (calendar-views precedent).

**Green** for every slice:
- `make lint`, `make test`, `make build`, the e2e specs the slice names (`make test-e2e` filtered by
  exact file names), then `make check` after the commit (a clean tree).
- A fresh worktree first needs `cd ui && npm ci` and `make ui-build`.
- New TS, Svelte and spec files get the Apache header (`make license`).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type and module the design names exists and compiles, with no behaviour change.
- Files:
  - `ui/package.json` + `package-lock.json`: `"markdown-it": "14.3.3"` (dependencies, exact) and `"@types/markdown-it": "14.2.0"` (devDependencies). Install with `npm install --before=2026-11-28` (npm ignores `.npmrc`'s minimum release age; conventions).
  - create `ui/src/lib/markdown.ts`: `NOTES_TAGS` (the design's full set). `hasNotes` (real: `src.trim() !== ""`). `renderNotes` and `toggleTask` stubs: `throw new Error("not implemented")`, unused params named `_`.
  - create `ui/src/lib/openurl.ts`: `import type { Browser } from "@wailsio/runtime"`, `UrlOpener = Pick<typeof Browser, "OpenURL">`, `setOpener` (stores it), and `linkTarget` / `openExternal` stubs (throw / reject "not implemented").
  - create `ui/src/lib/components/NotesView.svelte`: the design's `Props` (`notes`, `focus`, `onfocused`, `onstartedit`, `onclose`, `ontick`, `onopen`, `onpointer`). It renders an empty `<div role="group" aria-label="Notes" tabindex="-1">` and is not mounted anywhere yet.
  - modify `ui/src/lib/actions.ts`: `saveNotes(t, text, session?: string)` with the doc "no session = its own undo step". Modify `TaskRow.svelte`: `onnotes: (text: string, session?: string) => void`. Modify `TaskList.svelte` and `DayCell.svelte`: their lambdas pass `session` through. No behaviour change.
  - create `test/acceptance/markdown-notes/README.md`: header, an intro (UI feature, e2e + unit, AC-8's real-app step) and a table of all 20 ACs with "Tested in" filled from the design's AC map.
- Done when: green (svelte-check clean, existing vitest and e2e unchanged and passing).
- Depends on: —

## Slice E1 — Extract the mono font token
- ACs: none (refactor)
- Goal: `--font-mono: ui-monospace, "SF Mono", Menlo, monospace` in `ui/src/styles/tokens.css`. The `kbd` rule uses `font: 500 11px/1.2 var(--font-mono)`.
- Existing call sites migrated: `kbd` in `tokens.css` (the only inline mono stack; `grep -rn "SF Mono" ui/src` must then list only the token).
- Done when: green, with no visual change (`keyboard.spec.ts` and `command.spec.ts` still pass).
- Depends on: 0

## Slice 1 — Notes renderer and link policy (pure)
- ACs: AC-2, AC-9, AC-10, AC-12, AC-13, AC-14, AC-20 (unit parts: the elements, link targets, autolinks, images, raw HTML, the allowlist and the timing guard)
- Files:
  - `ui/src/lib/markdown.ts`:
    - A lazy singleton `MarkdownIt({ html:false, linkify:true, typographer:false })` with `validateLink = () => true`.
    - `renderNotes`: the token → DOM walker per the design's rendering table. It covers task items via `list_item_open.map[0]`, table alignment classes, links through `linkTarget` (denied ones become `span.dead`), images as links, unknown tokens as text, and fuzzy `www.` links as https.
    - `toggleTask` per the design (the regex, keeping the newline style, a no-op when the line doesn't match).
  - `ui/src/lib/openurl.ts`: `linkTarget` (parse with `new URL`, require an absolute scheme, deny javascript/vbscript/data/file/blob, return `URL.href`).
  - create `ui/src/lib/markdown.test.ts`, `ui/src/lib/openurl.test.ts`.
- Reuse: none in the app. markdown-it is new.
- Unit tests to add (table-driven):
  - **AC-2:** each construct renders its element. Tight lists add no `p`. A fence drops its info string.
  - **AC-9:** `linkTarget` table (mailto, slack://, https; javascript/JAVASCRIPT, vbscript, data, file, blob, `./rel`, `rel`, `//host`, empty) and the rendered `a` vs `span.dead`.
  - **AC-10:** `https://…`, `www.…` → `https://www.…`, `me@x` → `mailto:`.
  - **AC-12:** an image becomes `a` with the alt text, or the src when the alt is empty. There is no `img`.
  - **AC-13:** the `<b>`, `<script>`, `<img onerror>` and `<iframe>` inputs appear as text, and no such elements exist.
  - **AC-14:** a tree walk over hostile fixtures. Every element is in `NOTES_TAGS`, there are no `on*` attributes, no `style`, and every `href` passes `linkTarget`.
  - `toggleTask` table: nested, ordered `1)`, `>` blockquote, `[X]`, duplicate lines, CRLF, out of range, a non-task line, a `[x]: url` reference definition.
  - **AC-20 guard:** parse + DOM build of a generated 10k note averages under a generous jsdom bound (like `order.test.ts:291`). Write it so it doesn't flake: average over runs, with a bound noted as jsdom ≠ WebKit.
- Acceptance tests to turn green: none yet (the e2e parts need the UI, slice 2).
- Done when: green.
- Depends on: 0

## Slice 2 — Rendered notes in the row (mode, keys, focus, selection)
- ACs: AC-1, AC-3, AC-4, AC-5, AC-6, AC-7, AC-15, AC-16, AC-18, and the e2e parts of AC-2, AC-10, AC-12, AC-13
- Risk first: start with the **AC-18 text-selection spike** in WebKit (`-webkit-user-drag:none` + `user-select:text` on NotesView + `canDrag`/`notesPointer`). If WebKit won't select text inside the draggable `li`, stop and report a **deviation** with the fallback (move `draggableTask` to the row's `.line`) before building the rest.
- Files:
  - `NotesView.svelte`:
    - Rendering: the `{@attach}` keyed on `notes` that does `replaceChildren`, with focus kept on the root.
    - The focus `$effect` with `onfocused`.
    - Clicks: the `onstartedit` click guard (not inside `a` or `input.tick`, no selection inside). Link and checkbox clicks only `preventDefault` here and call `onopen`/`ontick` (wired in slice 4).
    - Keys: Esc or Shift+Enter → `onclose`, Enter without modifiers on the root → `onstartedit`, Enter/Space on a link → stopPropagation.
    - `onpointer` with `{ once: true }` window listeners, and the selection CSS.
    - Minimal layout CSS: `min-width:0`, `overflow-wrap`. The full option C styles come in slice 3.
  - `TaskRow.svelte`:
    - `notesEditing` latched by the textarea's `onfocus`; `showField`.
    - `notesFocus`: the `$effect.pre` on `expanded` going false → true, set in `onstartedit` and on Esc, cleared by the control that took focus. The textarea attachment focuses only when the flag is set.
    - Blur with the `document.hasFocus()` guard. `notesKeydown` Esc rules. `onclose = row.focus(); onexpand()`.
    - The `.notes` wrapper with `class:editing`.
    - The roving-focus guard extended to `.notes`. `canDrag` with `notesPointer`.
    - `ontick`/`onopen` passed as no-ops until slice 4.
  - Update existing e2e tests:
    - `notes.spec.ts:35,69`: after reload the disclosure shows rendered notes, so assert the rendered text or press Enter, then `toHaveValue`.
    - `keyboard.spec.ts:106`: the comment, and Esc now renders.
    - `command.spec.ts:50`: Esc on typed notes renders. `:81` uses empty notes and is unchanged; check it.
  - `TaskRow.test.ts`: the existing disclosure tests.
- Reuse: `actions.saveNotes`, `TaskStore.update`, `isTextField`, the `<svelte:window>` handlers' `defaultPrevented` checks. TaskList and CalendarGrid key code is untouched.
- Unit tests to add:
  - `NotesView.test.ts`: renders `notes`, re-renders on prop change (AC-16), click → `onstartedit`, click with a selection → nothing, link click → `preventDefault` and no `onstartedit`, Enter / Shift+Enter / Esc, `focus` → focused and `onfocused`.
  - `TaskRow.test.ts`:
    - keyboard expand of non-blank notes → the rendered notes are focused (AC-1);
    - blank → the field is focused (AC-7);
    - type into blank notes, advance 300 ms → the field is still mounted and focused (ARCH-1);
    - Esc → the rendered notes are focused, then a second Esc → `document.activeElement` is the row (AC-6);
    - blur while the window has no focus keeps the field.
- Acceptance tests to turn green (e2e `markdown-notes.spec.ts`): AC-1, AC-3, AC-4, AC-5, AC-6, AC-7, AC-15, AC-16, AC-18, plus the rendering checks of AC-2, AC-10 (link elements present), AC-12 (no image request) and AC-13 (no script ran).
- Done when: green, with `notes.spec.ts`, `keyboard.spec.ts`, `command.spec.ts`, `markdown-notes.spec.ts` and `calendar-views.spec.ts` passing (expected failing: AC-8, AC-9, AC-11, AC-17, AC-19, AC-20).
- Depends on: 1

## Slice 3 — Option C look (layout and tokens)
- ACs: AC-17, AC-19
- Files: `NotesView.svelte` styles and the `TaskRow.svelte` `.notes` wrapper styles, per the design's "Option C styles":
  - the margin rule (`--separator`, turning `--accent` under `.editing`, transitioned);
  - headings in the header label style;
  - links underlined in `--text-faint` (hover `--accent`), and `.dead` in `--text-muted`;
  - code and `pre` in `--font-mono` on `--surface-hover`, with `pre` scrolling;
  - `table { display:block; overflow-x:auto; max-width:100% }`, plus the alignment classes;
  - blockquote and hr;
  - task checks at 14px with a `--done-check` fill and struck-through done text;
  - the editing textarea in `--font-mono` 12px;
  - the 120 ms swap fade (0 under reduced motion through the tokens).

  Tokens only, no raw colours.
- Reuse: `--font-mono` (E1), the App header's label values, and the existing indent formula.
- Unit tests to add: none (presentational).
- Acceptance tests to turn green: AC-17 (in a list row and a week cell, the `pre`/`table` scroll width exceeds the client width while the row and cell widths stay the same) and AC-19 (`emulateMedia` light/dark: the computed colours of the heading, link, code, blockquote and table differ between schemes and equal the token values).
- Done when: green. A quick visual check of a list row and a week cell in light and dark against `design-options.html` option C (screenshots of the e2e page only, never the screen).
- Depends on: 2

## Slice 4 — Links open outside, task-list toggles
- ACs: AC-8, AC-9, AC-11
- Files:
  - `openurl.ts`: `openExternal` checks `linkTarget` again, does nothing without an opener, calls `opener.OpenURL`, and turns a `.catch` into `errors.warn(err, "Couldn't open the link")`.
  - `App.svelte`: `import { Browser, Window }`, then `setOpener(Browser)` before mount work.
  - `NotesView.svelte`: link `click`/`auxclick` and modifier clicks → `onopen(href)`. A checkbox click → `ontick(+data-line)`.
  - `TaskRow.svelte`: `onopen = (u) => void openExternal(u)`, and `ontick = (line) => onnotes(toggleTask(task.notes, line))` (no session).
- Reuse: `errors.warn`, `actions.saveNotes` (session optional, slice 0), core undo and `UndoMirror` (a missing session never merges).
- Unit tests to add:
  - `openurl.test.ts`: a fake opener gets the normalised URL; a denied URL is never handed over; no opener → no-op; a rejection → `warn`, not `report`.
  - `NotesView.test.ts`: link click → `onopen` with the href; checkbox click → `ontick(line)`.
  - `TaskRow.test.ts`: a tick calls `onnotes` with the toggled text and no session.
- Acceptance tests to turn green:
  - **AC-8:** `page.route("**/wails/runtime")` captures `{object:9, method:0, args:{url}}` and answers 200; `page.url()` is unchanged after a click, Cmd+click and Enter on a focused link; the notes stay rendered.
  - **AC-9:** the mailto and slack links reach the route, and the denied targets render as text with no `a`.
  - **AC-11:** a click flips the stored notes (API read-back) and the checkbox stays rendered; ⌘Z restores both.
- Done when: green, plus all of `markdown-notes.spec.ts` except AC-20.
- Depends on: 2

## Slice 5 — Never-wait guard, docs and ADR, real-app check
- ACs: AC-20
- Files:
  - create `test/e2e/markdown-notes-perf.spec.ts` (`@perf`, `test.use({ fakeClock:false })`, like `calendar-perf.spec.ts`): keydown Shift+Enter to the end of the first rAF, under 16 ms with 10k-character notes and under 50 ms with 100k code points (seeded through the API). Also a check that collapsed rows have no `role=group[name=Notes]`, in the main spec or as a TaskRow unit test.
  - `docs/adr/0023-markdown-notes-and-external-links.md`. **Re-check the number first** on `origin/main`, every local and remote branch, and every worktree (`git ls-tree`, `git worktree list`). Today 0021 is swipe-navigation's and 0022 likely subtasks' after its renumber.
  - `docs/architecture.md`: add the UI runtime rule (shell concerns: the window and opening URLs; runtime values only in `App.svelte`, lib seams type-only) and the seams row "UI → OS URL handler · `UrlOpener` · runtime `Browser.OpenURL`". Link the ADR.
  - `docs/design.md`: a "Notes" paragraph (rendered by default, click or Enter to edit, Esc or blur to render, the option C look, links open outside, raw HTML literal, images as links). The grid key table: Esc "… else close the notes (from editing: back to the rendered notes)", and an Enter-in-notes row.
  - `test/acceptance/markdown-notes/README.md`: final "Tested in" column.
- Real-app check (**human step**, per learnings): build the worktree bundle (`make build`), seed a scratch DB with notes holding a link, a mailto, a checklist and a code block, and launch `bin/Dayplan.app` with `DAYPLAN_DB`/`DAYPLAN_LOG`. The agent launches it and verifies it renders. **The human** clicks an https link (the browser opens, the app stays on the planner), ticks a checkbox, selects text with the mouse, and edits and leaves the notes.
- Done when: green, `make test-e2e` including the `@perf` spec run locally, the docs and ADR committed, and the human real-app check requested at the review gate.
- Depends on: 4 (and 3 for the docs' look description)

## Expected-failing tracker
All 20 ACs green at a9bbed2 (2026-12-05): markdown-notes.spec.ts 31/31, perf spec 2/2, full e2e 158 passed. AC-8, AC-11 and AC-18 also need the human real-app check.

| AC | Turned green in slice |
|----|-----------------------|
| AC-1 Rendered on expand | 2 |
| AC-2 Supported syntax | 1 (unit), 2 (e2e) |
| AC-3 Click to edit | 2 |
| AC-4 Enter to edit | 2 |
| AC-5 Leaving renders and saves | 2 |
| AC-6 Esc while editing | 2 |
| AC-7 Empty notes edit directly | 2 |
| AC-8 Links open outside | 4 (+ human real-app check in 5) |
| AC-9 Allowed/denied targets | 1 (unit), 4 (e2e) |
| AC-10 Autolinks | 1 (unit), 2 (e2e) |
| AC-11 Task-list toggle | 4 |
| AC-12 Images never load | 1 (unit), 2 (e2e) |
| AC-13 Raw HTML literal | 1 (unit), 2 (e2e) |
| AC-14 Sanitized output | 1 |
| AC-15 Calendar cells | 2 |
| AC-16 Remote change | 2 |
| AC-17 Layout containment | 3 |
| AC-18 Selecting stays rendered | 2 (spike first) |
| AC-19 Tokens light/dark | 3 |
| AC-20 Never wait | 1 (unit guard), 5 (e2e @perf) |
