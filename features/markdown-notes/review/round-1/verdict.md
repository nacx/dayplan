# Round 1 verdict: FIX
Lint, unit tests, build and the affected e2e specs all pass. Every AC is met and none of the findings is blocking. Three things need a fix this round, all small and local:
- **ADR back-reference (ARCH-1, major):** ADR 0001 has no "amended by 0023" note, though the repo does this for every other amended ADR.
- **Duplicated e2e helpers (CONS-1, major):** the notes helpers are copied across specs, which breaks a written convention.
- **Native "Open Link" path (SEC-1, PRAC-1):** I'm raising SEC-1 to fix because it reopens the exact failure ADR 0023 rules out ("the planner window navigates away") and the fix is one line. PRAC-1 rides along in the same file and the same handler area.

The full e2e run had one failure: the `reorder-perf` @perf test. It also fails on origin/main under the same load and is skipped in CI, so it doesn't come from this feature and isn't a fix item (see Rejected).

## Fix brief

### FX-1 (from ARCH-1) ADR 0001 needs an "amended by 0023" back-reference
- **Where:** `docs/adr/0001-wails-as-shell.md:3` (status line).
- **Problem:** ADR 0023 says it amends 0001: the shell now also opens URLs, and runtime values are imported only by `App.svelte`. ADR 0001 still reads only "accepted (2026-12-01)" and still says Wails is only the window shell. Every other amended ADR (0007, 0013, 0017 → 0020) has a back-reference.
- **Expected outcome:** the status line becomes something like `accepted (2026-12-01); amended by [0023](0023-markdown-notes-and-external-links.md): the shell also opens URLs (Browser.OpenURL); runtime values are imported only by App.svelte`. Use the same style as 0007 and 0013.

### FX-2 (from CONS-1) Move the shared notes e2e helpers and locators into `test/e2e/fixtures.ts`
- **Where:**
  - `test/e2e/markdown-notes.spec.ts:35-70` (`setNotes`, `seedNotes`, `rendered`, `disclosure`)
  - `test/e2e/notes-glyph.spec.ts:26-56` (`seedNotes`, `disclosure`, `renderedNotes`)
  - inline copies in `notes.spec.ts:43,56,69,87`, `command.spec.ts:66`, `keyboard.spec.ts:115,118`, `markdown-notes-perf.spec.ts:116-127`
- **Problem:** `conventions.md` says a helper used by two or more specs lives in `fixtures.ts`. Right now:
  - `seedNotes` is defined twice, and the two versions take the day argument differently: optional in one, defaulting to TUE in the other.
  - `disclosure(row)` is defined twice.
  - The rendered-notes locator `getByRole("group", { name: "Notes", exact: true })` has two names and about 6 inline copies.
  - The perf spec seeds notes through an inline `rpc("UpdateTask", …)`.
- **Expected outcome:**
  - **Shared helpers:** one `setNotes(page, id, notes)`, one `seedNotes(page, title, notes, day?)`, and locator helpers `renderedNotes(scope)`, `disclosure(row)` and, if it's used in more than one spec, `notesField(scope)`. Put them in `fixtures.ts`, or put the locators in `calendar.ts` if that's where row locators live.
  - **Migration:** move every listed spec onto the shared helpers. Keep the exact-match names, which stop "Show notes" from colliding with "Notes".
  - **`seedNotes` day default:** keep each call site's behaviour as it is. Where the markdown-notes spec relied on the TUE default, pass TUE explicitly.
  - **Assertions:** keep every assertion as strong as before. This is a pure refactor.
  - **Verification:** the affected e2e specs stay green: notes-glyph, notes, command, keyboard, markdown-notes and markdown-notes-perf.

### FX-3 (from SEC-1, PRAC-1) Links in rendered notes: no native context-menu navigation, and Space on a focused link
File: `ui/src/lib/components/NotesView.svelte`.
- **Problem 1 (SEC-1):**
  - The rendered notes are selectable text (`user-select: text`).
  - In release builds, Wails v3.1.0 uses context-menu mode `auto` (`contextmenu.ts`), which shows WebKit's native menu whenever text is selected. I confirmed this in `contextmenu.ts:47,69-78` in the module cache.
  - That menu can offer "Open Link", which navigates the webview natively and skips our click/auxclick handlers.
  - Wails has no macOS navigation policy (`decidePolicyForNavigationAction` exists only in `webview_window_ios.m`), so the planner would be replaced by the remote page. ADR 0023 says this must never happen.
- **Expected outcome 1:** the native context menu never appears over a rendered link, and right-clicking a link never navigates the app. Either:
  - set `--default-contextmenu: hide` on `.notes-view :global(a)`, or
  - add an `oncontextmenu` handler that calls `preventDefault()` when `linkOf(e)` is non-null.

  Add a unit or e2e assertion that a contextmenu event on a link is default-prevented (handler approach) or that the link carries the hide style (CSS approach). Context menus on non-link selected text are unchanged, so copying still works.
- **Problem 2 (PRAC-1):** lines 116-122 catch Enter and Space on a focused link and only stop propagation. The comment says the link "activates natively". That's true for Enter only: in WebKit, Space on an `<a>` scrolls the scroll region.
- **Expected outcome 2:** Space on a focused link does nothing visible (preventDefault plus stopPropagation; it doesn't open the link), and the list's Space handler still doesn't run. Enter still activates natively through the click path. Reword the comment to say only Enter activates natively. Extend the existing unit test ("keeps Enter and Space on a link from the rest of the app") to assert Space is default-prevented.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| UI-1, UX-1 | minor | No visible keyboard-focus cue on the rendered notes after Shift+Enter | Real gap, but it changes the visual design the user picked (option C) and `docs/design.md:17` ("No focus rings … the caret is the cue"). That makes it a visual decision for the user, not a review fix. Propose a muted tint of the margin rule on `.notes:has(.notes-view:focus)::before` for the final report. |
| PRAC-2, UX-2 | minor | Every task checkbox has the accessible name "Done" | Real a11y gap. The fix (`aria-labelledby` plus generated ids, or a `label` wrapper) widens the AC-14 attribute and tag allowlist and its hostile-fixture unit test. The checkboxes are `tabindex=-1` by settled decision. Do it as a follow-up and update AC-14 together. |
| CONS-2 | minor | Raw `17px` check width and `font-size: 12px` in TaskRow `.notes` / `.field` | The `17px` literal already existed before this diff (the diff only moves it), and no token for the check column exists. Extract it in a later styling pass, not this feature. |
| UI-2 | minor | Literal metrics in `.tick` repeat TaskRow `.check` | Deliberately smaller variant on a generated native input. Extract a shared check style if a third variant appears. |
| TEST-1 | minor | AC-17 e2e covers the list and week cell, not the month cell | The AC wording ("a calendar cell") is met. Parameterising it over week and month as AC-15 does is a cheap follow-up. |
| TEST-2 | minor | jsdom timing guard (50 ms) is looser than the AC-20 budget (16 ms) | As designed: a generous unit guard, with real budgets enforced in WebKit by `markdown-notes-perf.spec.ts` (passing). |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | Not scope creep: design.md:160,249 and ADR 0023:50 explicitly list middle click and modifier click as link activation that opens outside. |
| checks: `reorder-perf.spec.ts:104` @perf | Pre-existing and load-induced (load average 7–28). It also fails on an origin/main-only checkout, @perf specs are skipped in CI, and this diff doesn't touch reordering. Not a feature fix item. Round 2 checks should re-run it at low load if possible, for the record. |
| Diff-range typo (PRAC/SEC/ARCH learnings) | Process note, not a code finding. All reviewers used the correct base `d0e8f45`. See learnings. |

## Re-review scope for next round
- architecture (FX-1)
- consistency (FX-2)
- security (FX-3)
- practices (FX-3 Space handling; always)
- test: light check that FX-2 keeps every assertion as strong as before and FX-3 adds its assertion

## Learnings candidates
- **Wails context menu on macOS (architecture.md shell notes and the typescript stack Security section):**
  - Wails v3 has no navigation policy on macOS.
  - Its `auto` context-menu mode shows WebKit's native menu (with "Open Link") whenever text is selected.
  - Any UI that renders `<a>` in selectable text must also suppress the native context menu on links (`--default-contextmenu: hide` or a `contextmenu` preventDefault), not only intercept clicks.
- **Stale brain rule:** `.factory/architecture.md:27` ("the Wails runtime is allowed only for window concerns") no longer holds after ADR 0023. New rule:
  - shell concerns are the window and opening URLs;
  - runtime values are imported only by `App.svelte`;
  - lib seams (`windowfit.ts`, `openurl.ts`) import runtime types only and get values via setters.
  - Also add a seams row "UI → OS URL handler · `UrlOpener`".
- **Convention: ADR amendments.** When an ADR amends an earlier one, the same change adds "amended by [NNNN]" to the earlier ADR's status line. This is implicit in 0007, 0013 and 0017 today.
- **Convention: e2e helper sharing.** When a feature rewrites assertions across several existing specs, the shared locators and seed helpers move to `fixtures.ts` in the same change. This applies especially to exact-match role locators whose names collide (here "Show notes" vs "Notes").
- **Abstractions catalogue additions:**
  - `markdown.ts`: `renderNotes`, `toggleTask`, `hasNotes`, `NOTES_TAGS`. Extend `NOTES_TAGS` together with the AC-14 attribute test.
  - `openurl.ts`: `linkTarget` is the single link policy, plus `setOpener`, `openExternal` and `UrlOpener`.
  - The `NotesView` component.
  - The `saveNotes(t, text, session?)` rule: no session means its own undo step.
  - The `--font-mono` design token.
- **Accessibility (typescript stack checklist).** Native keyboard activation of `<a>` is Enter only; Space scrolls. Don't assume Space reaches the click path.
- **Conductor process.** Pass full SHAs, or verified short SHAs from `git log`, as the diff range in reviewer briefs. "d0e8f45f" didn't resolve.

## Relevant paths
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/docs/adr/0001-wails-as-shell.md
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/test/e2e/fixtures.ts
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/test/e2e/markdown-notes.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/test/e2e/notes-glyph.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.svelte
