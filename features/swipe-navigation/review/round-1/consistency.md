## Reviewer: consistency & duplication
## Scope checked
I read the diff for `ui/src/lib/pager.svelte.ts`, `ui/src/lib/swipe.ts`, `ui/src/lib/components/PageTrack.svelte`, and the `view.svelte.ts`, `dnd.ts` and `reveal.svelte.ts` changes. I also read the `TaskList` and `CalendarGrid` snippets and the e2e helpers in `fixtures.ts` and `calendar.ts`. I grepped `ui/src` and `test/` for similar helpers, the `-1 | 1` type, `NOOP`, and date formatting. I did not run any tooling.

The reuse is sound.
- `periodOf` and `neighbour` were extracted from `ViewState`, so `step` and the peek share one rule.
- `watchDrags` reuses `isDrag` and `monitorForElements` in `dnd.ts`.
- `swipeable` reuses `isTextField` and the `cssMs`/`cssVar` helpers from `motion`.
- `PageDir` is defined once in `view.svelte.ts`.
- `press`, `moveTo`, `pointOf` and `seedBusy` were moved out of the individual specs into shared helpers, not copied.
- The e2e `SwipeDir` is a deliberate separate declaration, because the e2e project cannot import UI code.

## Findings
### CONS-1 [minor] `NOOP` no-op callback defined in two components
- Where: `ui/src/lib/components/TaskList.svelte:114`, `ui/src/lib/components/CalendarGrid.svelte:111`
- Rule: duplication check (two near-copies). Both are one-liners, so this is below the "major" bar.
- Evidence: both files declare `const NOOP = () => {};` for the inert peek. No existing shared `noop` helper turned up in `ui/src`.
- Fix: if a third use appears, export one `noop` from a shared lib module. Otherwise leave it.

### CONS-2 [minor] `localDay` repeats the date-formatting body of `plusDays`
- Where: `test/e2e/calendar.ts:64` and `test/e2e/calendar.ts:196-199`
- Rule: duplication check
- Evidence: `localDay(d)` and the last two lines of `plusDays` both build `"YYYY-MM-DD"` from a `Date` with the same `padStart` code. `localDay` itself was moved unchanged from `calendar-perf.spec.ts`, so the second copy sits in the same file as the first.
- Fix: have `plusDays` return `localDay(d)`.

## Learnings candidates
- none
