<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Markdown notes: acceptance criteria

Every acceptance criterion of the markdown-notes feature (task notes rendered as Markdown, edited
as raw text in place) and where it is tested. The feature is UI only: the API, core and database
don't change and notes stay plain text, so there are no API-level tests in this folder. The
criteria are observed in the UI, so the tests drive the real UI against the real core in
`test/e2e`: `markdown-notes.spec.ts` (rendering, editing, links, task lists, calendar cells,
layout, selection, tokens) and `markdown-notes-perf.spec.ts` (`@perf`, the rendering budgets).
The rendering rules (elements, link policy, autolinks, images, raw HTML, the allowlist, the
task-list rewrite) are also UI unit tests in `ui/src/lib/markdown.test.ts` and
`ui/src/lib/openurl.test.ts`, and the mode and focus rules in `NotesView.test.ts` and
`TaskRow.test.ts`. AC-8 also has a manual step in the real app: the e2e browser has no system URL
handler, so it only observes the URL handed to the runtime, and a human checks that a click opens
the default browser while the app stays on the planner. The same check ticks a checklist item
(AC-11) and selects text with the mouse (AC-18) in the real webview. Each test carries a
`// AC-n:` comment.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | Rendered on expand | Given a task whose notes are `# Plan\n\nSome **bold** and *em* text\n\n- one\n- two`, When its row is expanded with Shift+Enter, Then the notes show a heading "Plan", the bold and emphasised text and a two-item bulleted list, with no raw markers and no editing field, and the rendered notes have keyboard focus. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/NotesView.test.ts`, `ui/src/lib/components/TaskRow.test.ts` |
| AC-2 | Supported syntax | Given notes with nested ordered and unordered lists, a blockquote, inline code, a fenced code block, a thematic break, a GFM table, `~~strikethrough~~`, a task list and a bare URL, When the row is expanded, Then each renders as its element: the list, blockquote, code, pre, hr, table with header cells, strikethrough, checkbox items and a link. | unit: `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-3 | Click to edit | Given an expanded row with rendered notes, When the user clicks the rendered text (not a link or a checkbox), Then an editing field replaces it in place, holding the exact stored Markdown, and has focus. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/NotesView.test.ts` |
| AC-4 | Enter to edit | Given an expanded row whose rendered notes have focus, When the user presses Enter, Then the editing field replaces them with the stored Markdown and has focus. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/NotesView.test.ts` |
| AC-5 | Leaving renders and saves | Given the notes field is being edited and `two` changed to `**two**`, When the field loses focus (a click elsewhere in the list), Then the change is persisted (read back from the API) and the notes show rendered with "two" in bold. | e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-6 | Esc while editing | Given the notes field is being edited, When the user presses Esc, Then the text is saved, the notes show rendered, the row stays expanded and the rendered notes have focus. When the user presses Esc again, Then the row collapses. | e2e (list and grid): `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/TaskRow.test.ts` |
| AC-7 | Empty notes edit directly | Given a task with empty or whitespace-only notes, When its row is expanded with Shift+Enter, Then an editing field with the "Notes" placeholder is shown and focused, as today. Given the user types nothing and leaves the field, Then the empty field with the placeholder remains. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/TaskRow.test.ts` |
| AC-8 | Links open outside the app | Given rendered notes containing `[site](https://example.com/a)`, When the user clicks "site", Then `https://example.com/a` is handed to the system's default handler, the app window stays on the planner, and the notes stay rendered. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/openurl.test.ts`, `ui/src/lib/components/TaskRow.test.ts`; manual: real-app check |
| AC-9 | Allowed and denied link targets | Given rendered notes linking to `mailto:a@example.com`, `slack://open`, `javascript:alert(1)`, `vbscript:x`, `data:text/html,x`, `file:///etc/hosts`, `blob:x` and `./relative`, Then the first two are clickable links that open like AC-8, and the others render their text as plain, non-clickable text with no link element. | unit: `ui/src/lib/openurl.test.ts`, `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-10 | Autolinks | Given notes containing `https://example.com`, `www.example.com` and `me@example.com` as bare text, Then they render as links to `https://example.com`, `https://www.example.com` and `mailto:me@example.com`. | unit: `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-11 | Task-list toggle | Given notes `- [ ] buy milk\n- [x] call Ann`, When the user clicks the "buy milk" checkbox, Then it shows checked, the notes stay rendered and the stored notes become `- [x] buy milk\n- [x] call Ann`. When the user then presses Cmd+Z, Then the stored notes and the checkbox return to unchecked. | unit: `ui/src/lib/markdown.test.ts` (`toggleTask`), `ui/src/lib/components/TaskRow.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts`; manual: real-app check |
| AC-12 | Images never load | Given notes `![logo](https://example.com/logo.png)`, When the row is expanded, Then "logo" renders as a link to `https://example.com/logo.png`, no image element exists, and no request is made to that URL. | unit: `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-13 | Raw HTML is literal text | Given notes containing `<b>hi</b>`, `<script>window.__x=1</script>`, `<img src=x onerror="window.__y=1">` and `<iframe src="https://example.com"></iframe>`, When the row is expanded, Then those strings show literally as text, no `b`, `script`, `img` or `iframe` element is created, and `window.__x` and `window.__y` stay undefined. | unit: `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-14 | Sanitized output | Given any notes, including the inputs of AC-2, AC-9, AC-12 and AC-13, Then the rendered notes contain only text formatting, headings, paragraphs, lists, task-list checkboxes, blockquotes, code and pre, hr, tables, line breaks and links; no element carries an event-handler attribute or an inline style, and every link target obeys AC-9. | unit: `ui/src/lib/markdown.test.ts`; e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-15 | Calendar cells | Given a task with notes in the week view, and the same task in the month view, When its row is expanded in the focused day cell, Then the notes render, edit, save and handle links as in AC-1 to AC-8. | e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-16 | Remote change while rendered | Given an expanded row showing rendered notes, When the notes change elsewhere (an undo, or an update through the API), Then the rendered notes show the new content without a reload. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/NotesView.test.ts` |
| AC-17 | Layout containment | Given notes with a 300-character code line and a 12-column table, When the row is expanded, in the list and in a calendar cell, Then the code block and the table scroll horizontally inside the notes, and neither the row nor the cell becomes wider. | e2e: `test/e2e/markdown-notes.spec.ts` |
| AC-18 | Selecting text stays rendered | Given rendered notes, When the user drags across the text to select it, Then the notes stay rendered and the selection remains, so it can be copied. | e2e: `test/e2e/markdown-notes.spec.ts`; unit: `ui/src/lib/components/NotesView.test.ts`; manual: real-app check |
| AC-19 | Tokens in light and dark | Given rendered notes with a heading, a link, inline code, a code block, a blockquote and a table, Then their type, spacing and colours come from the design tokens and change with the light and dark colour schemes. | e2e: `test/e2e/markdown-notes.spec.ts`; manual: UI review |
| AC-20 | Never wait | Given a collapsed row with notes, Then no Markdown rendering happens for it. Given notes of up to 10,000 characters, rendering them takes under one frame (16 ms); at the 100,000-code-point limit, under 50 ms. Both budgets are guarded by a benchmark. | unit: `ui/src/lib/markdown.test.ts` (timing guard), `ui/src/lib/components/TaskRow.test.ts` (no notes view in collapsed rows); e2e: `test/e2e/markdown-notes.spec.ts` (collapsed rows render nothing), `test/e2e/markdown-notes-perf.spec.ts` (`@perf`, the budgets) |
