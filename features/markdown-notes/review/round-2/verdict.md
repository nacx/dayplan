# Round 2 verdict: DONE
All three round-1 fixes landed and I checked each one in the code:
- **FX-1:** ADR 0001 now carries the "amended by 0023" note.
- **FX-2:** the shared notes helpers are in `test/e2e/fixtures.ts`, and the test reviewer confirmed no assertion was weakened.
- **FX-3:** `NotesView.svelte:107-111` stops the native context menu on links only, and `:124-131` stops Space on a focused link. Unit tests cover both.

No reviewer raised a blocking or major finding; the five round-2 findings are all minor. Lint, test, build and check all pass. The only e2e failure is the `reorder-perf` @perf test, which comes from machine load and was already rejected in round 1. Nothing went back and forth between rounds: each round-1 fix item was fixed once and stayed fixed.

## Fix brief
None.

## Ask the human
None. Two things for the final report and the real-app check:
- Launch the installed app and right-click a link in rendered notes. Expect no native menu, and the window must not navigate away. Right-clicking selected plain text should still show the menu. (Playwright can't reach WebKit's native menu, which is why TEST-1 below is deferred.)
- Deferred UI-1/UX-1 from round 1 is still open: there is no visible focus cue on rendered notes. Changing it is a visual decision for the user.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1, PRAC-1 | minor | Five inline `getByRole("textbox", { name: "Notes" })` locators without `exact`, and inline "Show notes" glyph locators, remain in `notes.spec.ts:30,70`, `command.spec.ts:59,89` and `keyboard.spec.ts:110` | I confirmed these by grep. The round-1 brief named the rendered-notes locator and the seed helpers, and those were moved. These textbox and glyph locators were not part of it. They work today (no other textbox name contains "Notes"), so the risk is a future strict-mode clash, not a current bug. Follow-up: switch them to `notesField(page)` and move `glyph(row)` into `fixtures.ts`. |
| TEST-1 | minor | Context-menu suppression is covered only by a jsdom unit test | The unit test does fail if the handler is removed. WebKit's native "Open Link" menu can't be tested in Playwright, so cover it in the real-app check above. |
| UI-1/UX-1, PRAC-2/UX-2, CONS-2, UI-2, TEST-1 (round 1), TEST-2 (round 1) | minor | Carried over from round 1 | Unchanged. The reasons are in the round-1 verdict. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | Not scope creep. Stopping Space on a focused link was required by round-1 FX-3 so that Space doesn't scroll and doesn't trigger the list's Space handler. The reviewer asks for no fix. It could optionally be noted in settled.md during learn. |
| SPEC-2 | Not scope creep. The context-menu suppression serves the spec goal that the app window never navigates (AC-8 and ADR 0023), and the round-1 FX-3 brief required it. |
| checks: `reorder-perf.spec.ts:104` @perf | Same as round 1: it comes from machine load (load average 7–12), it also fails on main, it is skipped in CI, and this feature doesn't touch reordering. |

## Re-review scope for next round
None. The verdict is DONE.

## Learnings candidates
These merge the round-1 candidates, which are still due in the learn phase, with what round 2 adds:
- **Wails v3 on macOS has no navigation policy (a confirmed pattern now).** Any `<a>` rendered in selectable text needs click, auxclick and `contextmenu` intercepted, plus `draggable="false"` / `-webkit-user-drag: none`. Otherwise no native path ("Open Link", a drop) is closed off from navigating the app window. Put this in the shell/webview notes in `architecture.md` and in the Security section of the typescript stack.
- **Stale brain rule:** `.factory/architecture.md:27` is out of date after ADR 0023. The shell's concerns are now the window and opening URLs. Runtime values are imported only by `App.svelte`, and lib seams (`windowfit.ts`, `openurl.ts`) import types only and get values through setters. Add a seams row "UI → OS URL handler · `UrlOpener`".
- **Convention: ADR amendments.** When an ADR amends an earlier one, the same change adds "amended by [NNNN]" to the earlier ADR's status line.
- **Convention: shared e2e helpers.** When a feature rewrites assertions across existing specs, move the shared locators and seed helpers into `fixtures.ts` in the same change, with exact-match names when role names can collide (for example "Show notes" vs "Notes"). Also replace any remaining inline copies of those locators, which is the gap CONS-1/PRAC-1 found this round.
- **Abstractions catalogue:**
  - `markdown.ts`: `renderNotes`, `toggleTask`, `hasNotes`, `NOTES_TAGS`. Extend `NOTES_TAGS` together with the AC-14 attribute test.
  - `openurl.ts`: `linkTarget` as the single link policy, plus `setOpener`, `openExternal` and `UrlOpener`.
  - The `NotesView` component.
  - The `saveNotes(t, text, session?)` rule: no session means its own undo step.
  - The `--font-mono` design token.
  - e2e test helpers in `fixtures.ts`: `setNotes`, `seedNotes`, `renderedNotes`, `notesField`, `disclosure`.
- **Accessibility (typescript checklist):** native keyboard activation of `<a>` is Enter only; Space scrolls.
- **Conductor process:** pass full SHAs as the diff range in reviewer briefs.

## Relevant paths
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.svelte
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.test.ts
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/test/e2e/fixtures.ts
- /Users/nacx/src/git-worktrees/dayplan-markdown-notes/docs/adr/0001-wails-as-shell.md
- /Users/nacx/src/dayplan/.factory/features/markdown-notes/review/round-2/
