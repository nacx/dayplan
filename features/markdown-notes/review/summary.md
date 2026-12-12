# Review summary: markdown-notes

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, ux, ui | 0 | 2 (ARCH-1, CONS-1) | 11 | 4 (ARCH-1, CONS-1, SEC-1, PRAC-1) | 8 (UI-1/UX-1, PRAC-2/UX-2, CONS-2, UI-2, TEST-1, TEST-2) | 2 (SPEC-1, reorder-perf check) | FIX |
| 2 | architecture, consistency, security, practices, test, spec (full range) | 0 | 0 | 5 | 0 | 2 (CONS-1/PRAC-1 inline locators, TEST-1 contextmenu e2e) | 3 (SPEC-1, SPEC-2, reorder-perf check) | DONE |

## Deferred
- No visible keyboard-focus cue on rendered notes (UI-1/UX-1): a visual decision for the user (option C, docs/design.md "the caret is the cue").
- Task checkboxes all named "Done" (PRAC-2/UX-2): needs aria-labelledby/id or a label wrapper, which widens the AC-14 allowlist and test.
- Raw 17px check width / 12px field font (CONS-2) and `.tick` literal metrics (UI-2): a later styling pass.
- AC-17 e2e covers list and week cell, not the month cell (round 1 TEST-1).
- jsdom timing guard looser than the AC-20 budget (round 1 TEST-2): by design; WebKit perf spec enforces the budget.
- Five inline non-exact `textbox "Notes"` locators and inline "Show notes" glyph locators in notes/command/keyboard specs (round 2 CONS-1/PRAC-1).
- Context-menu suppression covered only by a jsdom unit test (round 2 TEST-1): covered by the real-app human check.

## Final checks (HEAD cc73643)
make lint 0 · make test 0 (448 UI tests, Go) · make build 0 · make check clean · full e2e 166/167 (only reorder-perf @perf, load-induced, pre-existing on main, skipped in CI). markdown-notes.spec 31/31, markdown-notes-perf 2/2.

## Pending human step
Real-app click-through on the worktree bundle (links open outside incl. middle click and mailto, right-click on a link shows no menu and doesn't navigate, tick + ⌘Z, mouse selection, edit/leave, light/dark).

## After DONE
- Real-app check by the user: passed. User-requested change: the editing margin rule is neutral (--text-muted) instead of the accent, committed 923f4f5 and confirmed in the real app. Focus cue on rendered notes: user chose to leave it as is.
