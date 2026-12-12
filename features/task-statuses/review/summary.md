# Review summary: task-statuses

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|-------|-----------|----------|-------|-------|-------|----------|----------|---------|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 1 (PRAC-1) | 1 (CONS-1) | 14 | 2 (PRAC-1, PRAC-3) | 9 | 5 | FIX |
| 2 | practices, consistency, spec (full range) | 0 | 0 | 2 | — | 2 | 0 | DONE |

## Deferred
- Picker open/close wiring copied in TaskList and CalendarGrid (CONS-1/UI-2): extract a controller at the third row-anchored menu host (e.g. link-ui calendar).
- Check-box CSS copied in StatusMenu and TaskRow (ARCH-1/CONS-2/UI-1, r2 CONS-1): intentional, cross-referenced; extract at a third consumer.
- Duplicate validClient in Service.SetPhase (PRAC-2): harmless.
- Popover follows its anchor during ancestor transitions, for every Popover user (SPEC-1 r1): justified placement fix with a unit test.
- No test for Ctrl+click or for the picker closing when its task disappears (TEST-1): no AC; Ctrl+click is a human check.
- Done / In progress tooltips don't mention right-click (UX-1): AC-17 met; discoverability tweak for later.
- Home/End in the picker (SPEC-1 r2): standard menu keys, kept.

## Final checks (HEAD 579e2bf)
- make lint, make test, make check: exit 0 (conductor).
- make test-e2e: 235 passed + 1 known @perf flake (swipe-perf:105), passed 3/3 alone; task-statuses.spec.ts 13/13. Round 1 HEAD re-run: 235/235.
- make breaking: clean (round 1; round 2 touched no proto).

## Human checks (real app): passed — user confirmed 2026-12-06
Ctrl+click and right-click on the check (day, week, month), tag click/second click, Shift+S in the real app, option A look in light and dark, menu staying on the check while a week column widens.
