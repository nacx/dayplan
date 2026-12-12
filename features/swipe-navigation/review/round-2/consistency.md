## Reviewer: consistency & duplication
## Scope checked
I read the round-2 diff (9d448a8..HEAD): `swipe.ts`, `swipe.test.ts`, `TaskList.svelte` and `swipe.spec.ts`. I grepped `ui/src` for the empty-message strings and for `dayName` and `nameOfDay`. I did not open the brain files. `settled.md` was the only feature file I read. I ran no tests.
## Findings
No findings.

- **Empty message:** The change extracts the empty-day message into a single `empty` snippet in `TaskList.svelte`, used by both the live page and the peek. That removes what would have been a copy of the text. No other file contains those strings.
- **Day name:** The peek reuses the existing `dayName(d, offset)` from `view.svelte.ts`, which `App.svelte` and `CalendarGrid.svelte` also use. No new helper duplicates it. The `nameOfDay` import alias is needed because the `dayName` prop already uses that name in this component.
- **`#abandoned` flag:** `SwipeGesture` is the only gesture state machine, so the flag duplicates nothing. The new unit and attachment tests follow the neighbouring tests' pattern (`burst`, `run`, `it.each`, fake timers).
- **e2e:** The new e2e test and the per-swipe checks in the AC-11 test use the existing helpers (`shortSwipe`, `swipeIdle`, `peek`, `heading`). The AC-11 change narrows the test gap that `settled.md` records for review, which is not a re-raise.
## Learnings candidates
- none
