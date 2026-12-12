## Reviewer: test quality
## Scope checked
I reviewed the round-2 diff (6adb42f..HEAD) for the e2e specs, `fixtures.ts`, `NotesView.svelte` and `NotesView.test.ts`. I compared the removed and added assertion lines for weakening. I read checks.md and ran `npx vitest run src/lib/components/NotesView.test.ts`: 18 of 18 pass. I did not re-run the e2e suite or the race detector. I took checks.md's results for those: the only failure is the load-induced `reorder-perf` @perf case, which was rejected in round 1.
## Findings
### TEST-1 [minor] The context-menu suppression on links is covered only by a jsdom unit test
- Where: `/Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.test.ts` ("keeps the native context menu off links only"), `/Users/nacx/src/git-worktrees/dayplan-markdown-notes/ui/src/lib/components/NotesView.svelte` (`contextmenu`)
- Rule: design.md Security, "Navigation": every link path must keep the webview from navigating. The AC-8 e2e asserts `page.url()` after click, Cmd+click and Enter.
- Evidence: The new `contextmenu` handler and the Space handling on a focused link are asserted only in the unit test. `markdown-notes.spec.ts` has no `contextmenu` case. The unit test does fail if the handler is removed, because it checks `defaultPrevented` on a link and on plain text. So this is not a weak test. WebKit's native "Open Link" menu is not exercised in e2e, and it probably can't be in Playwright.
- Fix: Optional. Leave it as it is, and cover the real-WebKit behaviour in the real-app human check.
## Learnings candidates
- none

AC coverage: unchanged and complete from round 1 (a pure refactor).

Acceptance-test integrity: the changes to `markdown-notes.spec.ts`, `notes-glyph.spec.ts`, `notes.spec.ts`, `keyboard.spec.ts`, `command.spec.ts` and `markdown-notes-perf.spec.ts` are a refactor. The local `rendered`, `field`, `disclosure`, `setNotes` and `seedNotes` helpers moved into shared `fixtures.ts` (`renderedNotes`, `notesField`, `disclosure`, `seedNotes`, `setNotes`). No assertion was removed, loosened or skipped.

Conventions: the helper reuse follows the fixtures convention. Duplicated helpers were removed from three specs, so this improves conventions.

Flakiness: none introduced. The new tests use no sleeps or wall-clock time.
