## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I reviewed `d0e8f45..HEAD` in /Users/nacx/src/git-worktrees/dayplan-markdown-notes (HEAD 6adb42f). The range in the brief, `d0e8f45f..HEAD`, isn't a valid revision, so I used `d0e8f45`. I read every changed UI source file in full and checked it against the typescript stack review checklist, conventions/learnings and settled.md:
- ui/src/lib/markdown.ts
- ui/src/lib/openurl.ts
- ui/src/lib/components/NotesView.svelte
- ui/src/lib/components/TaskRow.svelte
- App.svelte, actions.ts, tokens.css and package.json

I also followed the save path through TaskList.svelte keydown, actions.ts and the store's `#intent`: the optimistic update is synchronous, so Esc→render sees the saved notes at once. I checked how markdown-it 14 tokenizes with `html:false`: raw HTML blocks become paragraphs, not `html_block`.

Commands run read-only in the worktree, all clean, and `git status` stayed clean:
- `ui`: `npm run check` (svelte-check, 0 errors and 0 warnings across 546 files) and `npm run format:check`
- `test/e2e`: `npm run check` (tsc)

No Go files changed, so I didn't re-run the Go linters (checks.md has `make lint` exit 0).

## Findings
### PRAC-1 [minor] The comment on Space for a focused link doesn't match what happens
- Where: ui/src/lib/components/NotesView.svelte:113-119
- Rule: Correctness of comments and behaviour (design.md "On a focused link, Enter and Space get stopPropagation only, so native activation fires the click path").
- Evidence: The branch catches Enter and Space on a focused link and only calls `e.stopPropagation()`. The comment says "A focused link activates natively (a click)". That is true for Enter but not for Space: browsers, WebKit included, don't activate an `<a>` on Space. Space's default action is to scroll. Failure scenario: the user Tabs to a link in the rendered notes and presses Space. Nothing opens, TaskList's Space (cycle status) is correctly suppressed, and the scroll region scrolls by a page. The design's claim that Space reaches the click path is wrong, and the existing unit test "keeps Enter and Space on a link from the rest of the app" only checks propagation.
- Fix: Either `preventDefault()` Space on a link so it does nothing, or call `link.click()` on Space if Space should open links. Then reword the comment to say only Enter activates natively.

### PRAC-2 [minor] Every task-list checkbox has the same accessible name, "Done"
- Where: ui/src/lib/markdown.ts:285 (`input.setAttribute("aria-label", "Done")`)
- Rule: typescript stack checklist, Accessibility ("semantic elements, labels").
- Evidence: Notes with several task items render several checkboxes, all named "Done". With VoiceOver's virtual cursor, each one reads as "Done, checkbox, checked/unchecked" with nothing to say which item it belongs to. The item text sits in the sibling `span`, which isn't associated with the checkbox. The checkboxes are `tabindex=-1` (settled), but screen readers still reach them.
- Fix: Associate the item text with each checkbox, for example by giving the span a generated id and setting `aria-labelledby` on the input. That would mean adding `id`/`aria-labelledby` to the fixed attribute set in AC-14 and its unit test. Alternatively, drop the `aria-label` and wrap the box and text in a `label`, though that would need `label` in NOTES_TAGS. If the AC-14 attribute set is meant to stay frozen, record this as accepted.

No blocking or major findings. Things I checked that came out correct:
- markdown.ts
  - The token→DOM walk keeps the stack balanced, including the task branch: it pushes li and span, skips paragraph_open and inline, then the paragraph_close and list_item_close tokens pop both.
  - Line numbering in `toggleTask` (capture-group split) matches markdown-it's `map`, including CRLF and lone CR.
  - The `?.filter(...) ?? null` override can't hand markdown-it's core linkify a `null` after `test()` succeeds.
  - Every href goes through `linkTarget`, which `openExternal` checks again before opening.
- TaskRow.svelte
  - The Esc→render path saves synchronously before `showField` flips.
  - `tickNotes` skips no-op toggles and saves with no session, so each toggle is its own undo step; the store only merges entries with a matching non-empty session.
- NotesView.svelte
  - Its window pointerup/pointercancel listeners are cleaned up through an AbortController.

## Learnings candidates
- The brief's diff range `d0e8f45f..HEAD` doesn't resolve (the commit is `d0e8f45032…`, so `d0e8f45f` is a wrong 8-character prefix). Briefs should use the full SHA or the exact short SHA from `git log`.
