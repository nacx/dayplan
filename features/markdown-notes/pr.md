## Summary

Task notes were plain text, so pasted links couldn't be clicked and checklists couldn't be ticked. An expanded row now shows its notes rendered as Markdown: CommonMark plus GitHub-style task lists, tables, strikethrough and autolinks. A click or Enter switches to the raw text in place, and Esc or leaving the field renders it again. Links open in the system's default app and never inside the app window.

**How:**
- `ui/src/lib/markdown.ts` parses with markdown-it 14.3.3 (raw HTML off) and builds the DOM node by node from its tokens. No HTML string is ever parsed, and only a fixed allowlist of elements and attributes can appear. Images become links (nothing loads), and a checkbox click rewrites that one line's `[ ]`/`[x]` and saves it as its own undo step.
- `ui/src/lib/openurl.ts` holds the single link policy (any absolute scheme except javascript, vbscript, data, file and blob) and opens links through Wails' `Browser.OpenURL`, which `App.svelte` injects. Wails has no macOS navigation policy, so every native path is closed: click, modifier and middle click, Enter, the context menu and dragging. ADR 0023 records this and amends ADR 0001.
- `NotesView.svelte` renders the notes in the expanded row, in the list and in week and month cells. `TaskRow` latches the editing mode on focus. Text stays selectable inside the draggable row. The margin rule under the check column turns grey while editing.
- `--font-mono` is extracted into the design tokens. Long notes stay inside the never-wait budget (100k characters render in about 35–38 ms in WebKit) through `content-visibility` on top-level blocks. The notes icon from #37 opens notes the same way as the disclosure.

Closes #17

## Review

2 review rounds; 18 findings raised, 4 fixed, 11 deferred, 3 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | opus 5.5 | 1, 2 | Runtime import rule, NotesView placement, the UrlOpener seam and the ADR amendment | 1 / 0 / 0 |
| Consistency | sonnet 5.5 | 1, 2 | Duplicated e2e helpers and locators across notes specs; token use | 1 / 2 / 0 |
| Practices | opus 5.5 | 1, 2 | Token→DOM walker balance, toggle line mapping, focus and key handling | 1 / 2 / 0 |
| Security | opus 5.5 | 1, 2 | HTML/link sanitizing, the URL hand-off to the OS, native navigation paths, new dependencies | 1 / 0 / 0 |
| Tests | sonnet 5.5 | 1, 2 | Every AC mapped to tests, acceptance-test integrity, timing guards | 0 / 3 / 0 |
| Spec | sonnet 5.5 | 1, 2 | Each AC traced through the code, non-goals and scope creep | 0 / 0 / 3 |
| UX | sonnet 5.5 | 1 | Keyboard flow between rendered and editing notes, accessibility | 0 / 2 / 0 |
| UI | sonnet 5.5 | 1 | Token use, reuse of existing styles, narrow cells and reduced motion | 0 / 2 / 0 |

### Approver verdict: **DONE** (round 2, opus 5.5)

> All three round-1 fixes landed and were checked in the code: ADR 0001 now points to 0023, the shared notes helpers live in the e2e fixtures without weakening any assertion, and links in rendered notes suppress the native context menu and ignore Space. No blocking or major findings remain, and lint, unit tests, build and check are green.

<details><summary>Deferred items (11)</summary>

| ID | Severity | Title | Reason |
|---|---|---|---|
| UI-1, UX-1 | minor | No visible keyboard-focus cue on rendered notes | A visual decision; checked in the real app and kept as is (the row's selection tint is the cue) |
| PRAC-2, UX-2 | minor | Every task checkbox is named "Done" | Fixing it widens the element/attribute allowlist and its test; follow-up |
| CONS-2 | minor | Raw 17px check width and 12px field font | The 17px literal predates this change and no token exists; later styling pass |
| UI-2 | minor | Literal metrics in the task check repeat the row check | Deliberately smaller variant on a generated input; extract on a third variant |
| TEST-1 (r1) | minor | Wide-notes scroll test covers the list and week cell, not the month cell | The AC's wording is met; cheap follow-up |
| TEST-2 (r1) | minor | Unit timing guard (50 ms) is looser than the 16 ms budget | By design; the WebKit perf spec enforces the real budgets |
| CONS-1, PRAC-1 (r2) | minor | A few non-exact `textbox "Notes"` and glyph locators remain inline in older specs | They work today; switch them to the shared helpers in a follow-up |
| TEST-1 (r2) | minor | Context-menu suppression is covered only by a unit test | Playwright can't reach WebKit's native menu; checked by hand in the real app |

</details>

## Acceptance tests

| AC | Test | What it checks |
|---|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L107) | `AC-1: notes are rendered on expand with Shift+Enter and focused` | Expanding shows the rendered heading, emphasis and list, with no raw markers and focus on the notes |
| [AC-2](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L158) | `AC-2: lists, blockquote, code, rule, table, strikethrough, tasks and links render` | Each construct renders as its element |
| [AC-3](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L231) | `AC-3: a click on the rendered text edits the raw notes in place` | A click shows the exact stored Markdown in a focused field |
| [AC-4](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L262) | `AC-4: Enter on the rendered notes edits the raw notes` | Enter on focused notes opens the raw field |
| [AC-5](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L277) | `AC-5: leaving the field saves and renders the notes` | Leaving persists the change and renders it |
| [AC-6](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L300) | `AC-6: Esc while editing renders the notes, a second Esc collapses` | Esc saves and renders with focus kept; a second Esc collapses the row |
| [AC-7](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L331) | `AC-7: empty/whitespace-only notes open the editing field directly` | Blank notes open the focused field, which stays after leaving |
| [AC-8](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L353) | `AC-8: links open outside the app` | Click, Cmd+click and Enter hand the URL to the system; the window stays on the planner |
| [AC-9](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L404) | `AC-9: allowed and denied link targets` | mailto and app schemes open; javascript, data, file, blob and relative targets are plain text |
| [AC-10](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L457) | `AC-10: autolinks` | Bare https, www. and email addresses become links |
| [AC-11](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L484) | `AC-11: a task-list checkbox toggles its line and undoes` | A click flips only that line in the stored notes; ⌘Z restores it |
| [AC-12](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L538) | `AC-12: images render as links and never load` | An image shows as an alt-text link and no request is made |
| [AC-13](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L567) | `AC-13: raw HTML is literal text` | HTML shows as text; no element is created and no script runs |
| [AC-14](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L594) | `AC-14: rendered notes hold only allowed elements and links` | Only allowlisted elements, no handlers or inline styles, only allowed links |
| [AC-15](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L643) | `AC-15: notes in the week/month view behave as in the list` | Render, edit, save, links and Esc work in calendar cells |
| [AC-16](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L706) | `AC-16: another client's change re-renders the notes` | A change from elsewhere (or an undo) re-renders without a reload |
| [AC-17](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L792) | `AC-17: wide notes scroll inside the row in the list` | Long code and wide tables scroll inside the notes; the row and cell don't widen |
| [AC-18](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L834) | `AC-18: dragging to select text keeps the notes rendered` | A mouse drag selects text without editing or dragging the row |
| [AC-19](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L972) | `AC-19: rendered notes follow the tokens in light and dark` | Colours, type and spacing come from the design tokens in both schemes |
| [AC-20](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes-perf.spec.ts#L111) | `AC-20: notes of 10,000 characters / 100,000 code points render within 16 / 50 ms` | Render budgets in WebKit; collapsed rows render nothing ([test](https://github.com/nacx/dayplan/blob/69096ee43fa278dddefae09b2816f445a4497410/test/e2e/markdown-notes.spec.ts#L145)) |

Edge cases have their own tests: entities and escapes, link or checkbox clicks that don't edit, a URL the system can't open, identical task lines, a toggle after another client's change, an undo re-render, the week cell's wide notes, and the filter matching raw notes. The context menu, middle click and mailto were also checked by hand in the real app.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
