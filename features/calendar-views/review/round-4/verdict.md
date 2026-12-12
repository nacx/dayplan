# Round 4 verdict: DONE
All checks pass at 0f62e0f: lint, test, build, e2e (125 passed) and local perf. Both round-3 fixes landed and the reviewers confirmed them. FX-1 adds `--sticky-top` to the month ScrollRegion, used as both the weekday row's height and the region's `scroll-padding-top`. A new e2e test guards it: it checks the condition the brief asked for and has a `scrolled` guard so it can't pass without scrolling. FX-2 builds the drag helpers from `pointOf`/`press`/`moveTo`, keeps the same behaviour and removes no assertions. There are no blocking or major findings. The surviving minors aren't worth another round. Nothing oscillates: the round-3 fixes don't touch the round-1 fixes, and round 2 had no fixes.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1, UX-1, TEST-1, CONS-2 (merged) | minor | The 17px `--sticky-top` assumes the weekday label's line height | Confirmed in CalendarGrid.svelte:580 and :655-662. `.weekday` is 11px with no `line-height` set anywhere (grep found none for it), and the row is now fixed at `height: var(--sticky-top)` with border-box. Today 13px of text plus 4px padding makes 17px, and the new e2e test fails if the label grows past that. The app is macOS-only with a fixed system font, so the risk is low, and `overflow` is visible, so a mismatch would spill by a pixel rather than clip. Cheap follow-up: put `line-height: 13px` (or a token) on `.weekday, .corner` and note the 13 + 4 sum in the comment next to `--sticky-top`. |
| CONS-3 | minor | ScrollRegion doc comment line is too long | Confirmed: ScrollRegion.svelte:23 is 106 columns. Lint passes, and CalendarGrid.svelte already has seven lines over 100 columns, so this is cosmetic. Re-wrap it in the follow-up above. |
| CONS-1 | minor | Press-and-nudge drag start is still copied across specs | Real, but the copies in reorder*.spec.ts predate this feature. This diff reduced the duplication inside calendar-drag.spec.ts as the brief asked. Moving `press`/`moveTo` into `test/e2e/fixtures.ts` is a cross-feature cleanup. |
| Round-3 PRAC-1 | minor | The edge-scroll loop keeps scheduling frames when the region can't scroll further (dnd.ts:174-185) | Still deferred, reason unchanged. |
| Round-3 PRAC-2 | minor | The perf test avoids the edge-scroll path | Still deferred, reason unchanged. |
| Round-2 and round-1 deferrals | - | As in the earlier verdicts | Still stand. That includes the CONS-1 row-key table follow-up and the hand-checked window fit. |

## Rejected
None.

## Re-review scope for next round
None. The feature is done.

## Learnings candidates
- **Sticky headers in scroll regions:** give the header a pinned height, set from a token or an explicit `line-height`, and pass the same value to the region as `scroll-padding-top`, here through `--sticky-top`. Without the explicit line height, the fixed height silently depends on font metrics. Three reviewers raised this on their own. Add it to the UI conventions next to the round-3 candidate "sticky headers need matching scroll-padding-top".
- **Recurring, now confirmed across features:** e2e drag primitives (press, nudge to start WebKit's native drag, the late extra move) are copied per spec. Promote `press`/`moveTo`/`pointOf` into `test/e2e/fixtures.ts`. Add a convention that shared pointer and drag helpers live there, with the WebKit workarounds documented once.
- **Carried from round 3:** brain staleness. conventions.md:52 still says the document scroll survives an `{#if}` view swap, which is no longer true. Replace it with a "scroll regions, not the document" convention. Also add ScrollRegion (with `fill` and `--sticky-top`), REGION, scrollOnDrag/edgeSpeed and the e2e helpers in `test/e2e/calendar.ts` to abstractions.md.

Files:
- Round 4 reports and checks: /Users/nacx/src/dayplan/.factory/features/calendar-views/review/round-4/
- Deferred sticky-top follow-up: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte (lines 580, 655-662) and /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/ScrollRegion.svelte (line 23)
- Shared e2e helper target: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/fixtures.ts
