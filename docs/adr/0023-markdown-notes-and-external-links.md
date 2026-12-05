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

# 23. Markdown notes and external links

**Status:** accepted (2026-12-05), amends [0001](0001-wails-as-shell.md)

**Context.** Task notes are plain text of at most 100,000 code points, edited in place in the
expanded row. People write them in Markdown (lists, checklists, links, code) and want them read
rendered, with links that open in the browser or the app they belong to, without a preview pane
or a mode switch (tenets 1 and 2). The notes are user text, possibly pasted from anywhere, shown
inside the app's own webview: rendering must never run script, load anything from the network or
navigate the planner away. Wails v3 on macOS has no navigation policy, so a link followed by the
webview replaces the app. Rendering must also stay within a frame for normal notes and never make
anyone wait (tenet 9).

**Decision.**
- **Storage unchanged.** Notes stay plain text in the core and the API. Markdown is a UI concern:
  the core never parses it, and other clients may show the raw text.
- **Rendering.** The UI renders CommonMark with the GFM tables, strikethrough, task lists and
  autolinks (`markdown-it`, `html:false`) through a token-to-DOM walker (`renderNotes`). It never
  parses HTML: it creates only an allowlisted set of elements with fixed attributes and sets text
  through `textContent`, and an unknown token becomes text (fail closed). Raw HTML shows
  literally; images never load and become links to their source, labelled by their alt text.
  Bare-text autolinks follow GFM: `http(s)` URLs, emails, and hosts starting `www.` (as https).
- **Rendered by default, edited raw.** An expanded row shows its notes rendered; a click or Enter
  edits the raw text in place, and Esc or leaving the field renders it again. Blank notes are the
  field. A task-list checkbox flips its source line (`[ ]` ↔ `[x]`) and saves at once as its own
  undo step. Only expanded rows render notes, and offscreen blocks of long notes skip style and
  layout (`content-visibility`), so expanding or leaving the field takes under 16 ms for 10,000
  characters and under 50 ms at the 100,000 limit.
- **Link policy.** One function (`linkTarget`) decides, at render and again before opening: a
  link must be absolute with a scheme, and `javascript:`, `vbscript:`, `data:`, `file:` and
  `blob:` are denied. Every other scheme opens, app schemes included (`slack://`, `obsidian://`),
  by the user's choice. A denied link renders as its text.
- **External links (amends 0001).** The shell's concerns are the window **and opening URLs**. A
  link activation (click, modifier click, middle click, Enter) always prevents the webview's
  default and hands the URL to the OS through the `UrlOpener` seam, implemented by the Wails
  runtime's `Browser.OpenURL`. The UI imports runtime values only in `App.svelte`; lib seams
  (`windowfit.ts`, `openurl.ts`) import types only, so a web shell can supply e.g. `window.open`.

**Consequences.** A pasted note can hand a crafted URL to any registered app handler, after a
click; Wails validates it again and runs `open(1)` without a shell, and the residual risk is
accepted. URLs that Wails rejects (a space, `;`, `$`, and similar) do nothing and are logged. The
UI ships `markdown-it` (pinned, created on the first render). Keyboard users toggle a checklist
item by editing the raw text, since the checkboxes stay out of the Tab order like every row
control. Offscreen blocks of long notes have an estimated height until they scroll into view.
