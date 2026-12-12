# Support Markdown in task notes
Source: https://github.com/nacx/dayplan/issues/17 · Size: medium · Format: lean

## Problem
Task notes are plain text in an autosizing textarea. Users paste links, checklists, code and
emphasis into them, and these show as raw markup: the links can't be clicked and the checklists can't be ticked.

## Goals
- An expanded row shows its notes rendered as Markdown: CommonMark, plus GitHub-style task
  lists, tables, strikethrough and autolinks.
- Editing stays in place (tenet 1). A click or a key switches the notes to the raw text,
  and leaving the field renders them again. There is no split preview and no toolbar.
- Links open in the system's default handler (the browser for web links), never inside the app window.
- The rendered output is safe. No script, event handler, iframe or other embedded content
  runs, and no remote resource (images included) loads.
- The never-wait budgets hold (tenet 9). Only expanded rows render Markdown.
- The rendered notes follow the design tokens in light and dark mode (tenet 11, `docs/design.md`).

## Non-goals
- Any API, protobuf or database change. Notes stay plain Markdown text with the same limit
  (100,000 Unicode code points).
- A split preview, a formatting toolbar or Markdown shortcuts while typing.
- Syntax highlighting in code blocks. Math, diagrams, footnotes, emoji shortcodes, HTML passthrough.
- Loading images of any kind, remote or local.
- Showing notes, rendered or raw, in collapsed rows. The "Has notes" glyph is unchanged.
- Markdown in task titles.
- Highlighting filter matches inside notes. The `/` filter keeps matching the raw notes text,
  as it does today.

## Behavior

**Reading.** When a row is expanded (Shift+Enter on the selected row, or a click on the
disclosure), a row with notes shows them **rendered** in the notes area. If the row was expanded
with the keyboard, focus is on the rendered notes. The task links (`TaskLinks`) stay below the notes, as today.
The same applies wherever rows expand: the today list, and the focused cell of the week and month views.

**Editing.** A click on the rendered notes (anywhere except a link or a task-list checkbox), or
Enter while the rendered notes have focus, replaces them in place with the raw-text field. The field holds the
stored Markdown, is focused, and autosizes as it does today. Saving is unchanged: debounced while
typing, immediate on leaving, and one editing session is one undo step.

**Leaving.** When the field loses focus (a click elsewhere, Tab), the text is saved and the notes
render again. Esc while editing does the same: it saves, renders, keeps the row expanded and
puts focus on the rendered notes. Esc on the rendered notes collapses the row, and the list's
existing Esc chain (collapse, then the bar, then clear the filter) is otherwise unchanged.

**Empty notes.** A row with no notes (empty, or whitespace only) has nothing to render. Expanding
it shows the empty editing field with its "Notes" placeholder, focused when expanded by keyboard,
exactly as today.

**Links.** Explicit links, autolinks (`https://…`, `www.…` → `https://www.…`, and email
addresses → `mailto:`) and reference links are clickable when their target is an absolute URL
whose scheme is **not** `javascript:`, `vbscript:`, `data:`, `file:` or `blob:`. Clicking one
opens it in the system's default handler: the browser for `http(s)`, the mail app for
`mailto:`, the owning app for schemes like `slack://`. The app window never navigates, and the
notes don't enter editing. Any other target (a denied scheme, or a relative or scheme-less target)
renders as plain, non-clickable text.

**Task lists.** `- [ ]` / `- [x]` items render as checkboxes. One click toggles the item:
the stored Markdown flips between `[ ]` and `[x]` for that item only, it is saved at once, the
notes stay rendered, and Cmd+Z restores the previous state.

**Images and raw HTML.** An image renders as its alt text (or its URL if the alt text is empty),
linked to the image URL under the link rules above. Nothing is fetched. Raw HTML in the notes,
block or inline, is shown literally as text and never interpreted.

**Remote updates.** While the notes are rendered, a change made elsewhere (undo, another client)
re-renders them. While they are being edited, the local text wins, as it does today.

**Layout.** The rendered notes sit where the field sits today and use the same width. Long
code lines and wide tables scroll horizontally inside the notes area and never widen the row,
the list or the calendar cell. Dragging to select rendered text does not enter editing, so the
text can be copied.

## Acceptance criteria
Notes are set through the API or by typing. "Rendered" is observed in the DOM.

- **AC-1** Rendered on expand
  Given a task whose notes are `# Plan\n\nSome **bold** and *em* text\n\n- one\n- two`.
  When its row is expanded with Shift+Enter, then the notes area shows a heading "Plan", the bold
  and emphasised text, and a two-item bulleted list. The raw markers (`#`, `**`, `- `) are not
  visible, no editing field is present, and the rendered notes have keyboard focus.
- **AC-2** Supported syntax
  Given notes that use each of these: ordered and unordered lists (nested), a blockquote, inline code, a fenced code block,
  a thematic break, a GFM table, `~~strikethrough~~`, a task list and a bare URL. When the row is
  expanded, then each one renders as its element: the list, blockquote, code, pre, hr, table
  with header cells, strikethrough, checkbox items and a link.
- **AC-3** Click to edit
  Given an expanded row with rendered notes. When the user clicks the rendered text (not a link or
  a checkbox), then an editing field replaces it in place. The field contains the exact stored
  Markdown and has focus.
- **AC-4** Enter to edit
  Given an expanded row whose rendered notes have focus. When the user presses Enter, then the
  editing field replaces them with the stored Markdown and has focus.
- **AC-5** Leaving renders and saves
  Given the notes field is being edited and the user changed `two` to `**two**`. When the field
  loses focus (a click elsewhere in the list), then the change is persisted (it is in the task read
  back from the API) and the notes show rendered with "two" in bold.
- **AC-6** Esc while editing
  Given the notes field is being edited. When the user presses Esc, then the text is saved, the
  notes show rendered, the row stays expanded and the rendered notes have focus. When the user
  presses Esc again, then the row collapses.
- **AC-7** Empty notes edit directly
  Given a task with empty notes, or notes that are only whitespace. When its row is expanded with
  Shift+Enter, then the editing field is shown and focused, as today, holding the stored text
  (so the "Notes" placeholder shows when the notes are empty). Given the user types nothing and
  leaves the field, then the editing field remains (not a rendered view).
- **AC-8** Links open outside the app
  Given rendered notes containing `[site](https://example.com/a)`. When the user clicks "site",
  then `https://example.com/a` is handed to the system's default handler, the app window stays
  on the planner (no navigation, no new window inside the app), and the notes stay rendered.
- **AC-9** Allowed and denied link targets
  Given rendered notes with links to `mailto:a@example.com`, `slack://open`, `javascript:alert(1)`,
  `vbscript:x`, `data:text/html,x`, `file:///etc/hosts`, `blob:x` and `./relative`. Then
  the first two are clickable links and open like AC-8. Each of the others renders its text as
  plain, non-clickable text with no link element.
- **AC-10** Autolinks
  Given notes containing `https://example.com`, `www.example.com` and `me@example.com` as bare
  text. Then they render as links to `https://example.com`, `https://www.example.com` and
  `mailto:me@example.com`.
- **AC-11** Task-list toggle
  Given notes `- [ ] buy milk\n- [x] call Ann`. When the user clicks the "buy milk" checkbox,
  then it shows checked, the notes stay rendered, and the stored notes become
  `- [x] buy milk\n- [x] call Ann` (the rest of the text is unchanged). When the user then presses Cmd+Z,
  then the stored notes and the checkbox return to unchecked.
- **AC-12** Images never load
  Given notes `![logo](https://example.com/logo.png)`. When the row is expanded, then "logo"
  renders as a link to `https://example.com/logo.png`, no image element exists, and no request is
  made to that URL.
- **AC-13** Raw HTML is literal text
  Given notes containing `<b>hi</b>`, `<script>window.__x=1</script>`,
  `<img src=x onerror="window.__y=1">` and `<iframe src="https://example.com"></iframe>`. When the row is
  expanded, then those strings are visible literally as text. No `b`, `script`, `img` or `iframe`
  element is created, and `window.__x` and `window.__y` stay undefined.
- **AC-14** Sanitized output
  Given any notes, including the inputs of AC-2, AC-9, AC-12 and AC-13. Then the rendered notes
  contain only these elements: text formatting, headings, paragraphs, lists, task-list checkboxes,
  blockquotes, code and pre, hr, tables, line breaks and links. No element carries an event-handler
  attribute or an inline style, and every link target obeys AC-9.
- **AC-15** Calendar cells
  Given a task with notes in the week view, and the same task in the month view. When its row is
  expanded in the focused day cell, then the notes render, edit, save and handle links as in AC-1
  to AC-8.
- **AC-16** Remote change while rendered
  Given an expanded row showing rendered notes. When the notes change elsewhere (an undo, or an
  update through the API), then the rendered notes show the new content without a reload.
- **AC-17** Layout containment
  Given notes with a 300-character code line and a 12-column table. When the row is expanded, in
  the list and in a calendar cell, then the code block and the table scroll horizontally inside
  the notes area, and neither the row nor the cell becomes wider.
- **AC-18** Selecting text stays rendered
  Given rendered notes. When the user drags across the text to select it, then the notes stay
  rendered and the selection remains, so it can be copied.
- **AC-19** Tokens in light and dark
  Given rendered notes with a heading, a link, inline code, a code block, a blockquote and a table.
  Then their type, spacing and colors come from the design tokens, and they change with the
  light and dark color schemes (no hard-coded colors). Checked by an e2e color-scheme comparison
  and by UI review.
- **AC-20** Never wait
  Given a collapsed row with notes, then no Markdown rendering happens for it. Given notes of up
  to 10,000 characters, rendering them (on expand, or on leaving the field) takes under one
  frame (16 ms). Given notes at the 100,000-code-point limit, rendering takes under 50 ms. Both
  budgets are guarded by a benchmark.

## Edge cases & errors
- Whitespace-only notes → treated as empty (AC-7).
- A link's text looks like a URL but its target is denied → plain text (AC-9).
- HTML entities and backslash escapes render per CommonMark. Raw HTML stays literal (AC-13).
- A checkbox click while another client changed the notes → the toggle applies to the notes as
  currently shown and saves like any edit (latest write wins, as for notes today) (AC-11, AC-16).
- Several identical task-list lines → only the clicked item flips (AC-11).
- The default handler can't open a URL (no app registered for the scheme) → nothing happens in
  the app and no error UI is shown (no modal, tenet 1). Out of scope to report.
- Notes at the maximum length → render within the AC-20 budget, and editing is unchanged.
- A filter (`/`) is active → it still matches the raw notes. The notes render without highlights (non-goal).
- Running in a plain browser (e2e server, no Wails) → links still never navigate the planner
  page, and the "handed to the default handler" step is observable to tests (AC-8). The design
  decides how.
- Existing notes e2e tests that type into a non-empty notes field right after expanding must move
  to the new flow (expand → Enter → type). Flows on empty notes are unchanged (AC-7).

## Open questions
None.
