## Summary

In the week and month views, a click on a day's empty area adds a task in place, but the list view did nothing on a click below the last task, so adding at the end meant going back up to the bar. Now a click anywhere below the list's rows opens the in-place new-task line at the end of the shown day. Hovering that space, in every view, shows a faint "+ Add a task" where the line will open.

**How:**
- Extracted the day cell's empty area into a shared `AddArea` component (click opens the line, optional drop target, hover hint that hides where it doesn't fit through a CSS container query); the list, week columns and month cards all use it.
- The list's scroll region and page track now fill the window like a week column, so the whole space below the rows is the target. The list's new-task line gains an end-of-day form that appends after every task of the day, including hidden or filtered ones.
- The `/` text filter turns the click and the hint off; the priority filter gives the new task its level. Shift+Tab out of the last block now also goes back to the end of the day.
- New `ui/src/lib/focus.ts` (`focusEnd`, `focusOnMount`), used by the new-task line and its new `focus()`.

## Review

2 review rounds; 5 findings raised, 3 fixed, 2 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | Every AC traced through TaskList, AddArea and DayCell; blur/click ordering of the line; test integrity of the e2e edits; container-query scope | 2 / 2 / 0 |
| UX | Sonnet 5.5 | 1, 2 | Hover hint accessibility (aria-hidden, hover-only), keyboard paths unchanged, copy, consistency across views | 0 / 0 / 0 |
| UI | Sonnet 5.5 | 1, 2 | Component reuse, tokens, the hint's geometry against the new-task line, visual states | 1 / 0 / 0 |

### Approver verdict: **DONE** (round 2, Opus 5.5)

> The one major gap (no test for a cell too short for the hint) is covered by a new e2e case that measures its precondition and was shown by a mutation run to reach the container query. All 14 ACs pass on the full range; the hint's copied geometry is cross-referenced in both components.

<details><summary>Deferred items (2)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | No test for Tab then Shift+Tab on the end line when hidden tasks follow the last block | Agreed at design; the visible paths are covered; worth a test later |
| minor | TaskRow and StatusMenu still hand-roll the caret-at-end focus | Switch them to `focusEnd` when next touched |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L213) | A click below the last task opens a focused, empty line after it, and nothing stays selected |
| [AC-2](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L253) | A click far below a single task, near the bottom of the window, still opens the line |
| [AC-3](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L272) | Enter adds at the end of the day and chains in typed order, still there after a reload |
| [AC-4](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L321) | On another day, the task is added to that day, not today |
| [AC-5](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L350) | A blank Enter adds nothing; Esc, or a click on a row with the line empty, closes it |
| [AC-6](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L378) | After a subtask as the last row, the new task is top-level, after the block |
| [AC-7](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L403) | After a completed (or fading) last task, the new task goes after it, unfinished |
| [AC-8](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L452) | On an empty day a click (on or below the message) opens the line and hides the message; Esc brings it back |
| [AC-9](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L495) | With the `/` filter on, a click below the rows or on "No matches." opens nothing |
| [AC-10](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L528) | With the priority filter on, the new task takes its level and stays visible |
| [AC-11](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L555) | A second click keeps one line, focused, with its draft |
| [AC-12](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L578) | The bar, `n`, and Enter on the last row's title edit behave as before |
| [AC-13](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L618) | The list's hover hint shows below the last row, goes when the pointer leaves, opens the line in its place, and not while the line is open or filtering |
| [AC-14](https://github.com/nacx/dayplan/blob/01a3f53364d58f7c30e157d87744c6a45eb246ff/test/e2e/list-inline-add.spec.ts#L700) | Week columns and month cards show the same hint; none on a "+N more" card or where the area is too short, whose click still adds |

All 22 tests run in the e2e suite against the real core. The look of the hover hint in light and dark mode is still to be checked by eye in the app.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
