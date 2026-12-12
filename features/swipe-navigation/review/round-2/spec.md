## Reviewer: SPEC (spec compliance, round 2)
## Scope checked
I traced each AC from the wheel event through `swipeable` and `SwipeGesture` to `Pager` and `ViewState.step`, and from the keys and buttons in `App.svelte` through `Pager.go`. I read `ui/src/lib/swipe.ts`, `ui/src/lib/pager.svelte.ts`, `ui/src/lib/dnd.ts` (the `watchDrags` addition), and the diffs of `App.svelte` and `view.svelte.ts`. I also read `checks.md` (lint, unit, e2e and `make check` all pass, with the known load flakes). I did not re-run the test suites and did not open the Svelte components, e2e specs or docs. The e2e spec names in `implementation-notes.md` are my only evidence for AC-1 to AC-17, AC-11 and AC-14 included.

## Findings

| AC | verdict | evidence |
|---|---|---|
| AC-1, AC-2 | met | `swipe.ts:109-112` commits with a sign-based `dir`. `swipe.ts:184` calls `pager.go`, which calls `view.step` (`pager.svelte.ts:95`). Keys and buttons go through the same `pager.go` (`App.svelte:113-114`, `188`, `209`). |
| AC-3, AC-4 | met | `step` is `focusDay(neighbour(dir))` (`view.svelte.ts:196-198`). A month uses `addMonths`, which clamps; a week uses ±7 days. |
| AC-5 | met | `commit.dir` is the sign of Σdx (`swipe.ts:112`), and the notes say WebKit's `deltaX` already follows the system scroll direction. |
| AC-6 | met | After a commit the phase is `committed` and every later event returns `consumed` until a gap longer than 30 ms (`swipe.ts:97-98`). |
| AC-7 | met differently, settled | A new swipe is recognised by a pause longer than 30 ms in wheel events, not by deltas rising again (`swipe.ts:89`). `settled.md:9-10` records that the rise-again heuristic was dropped after it over-fired on the user's real trackpad, and that 30 ms was tuned there. |
| AC-8 | met | Below 80 px the signal is `track`, and the idle timer (`swipe.ts:151-153`) or an abandoned swipe (`swipe.ts:91`) calls `pager.settle`, which springs the page back. |
| AC-9, AC-10 | met | A vertical lock returns `scroll` and leaves the event alone (`swipe.ts:107`). A horizontal lock calls `preventDefault` on `pending`, `track`, `commit` and `consumed` (`swipe.ts:169-189`). |
| AC-11 | met | `dragging` is fed by `watchDrags` (`dnd.ts:243-248`) and checked in `ignored` (`swipe.ts:158-161`). Round-1 fix FX-2 added the mutation-checked list e2e. |
| AC-12 | met | `ignored` skips a focused text field that is the event target (`swipe.ts:161`). On commit the active text field is blurred, like a ‹ › click (`swipe.ts:182-183`). |
| AC-13 | met | `target.closest('[role="dialog"]')` is ignored (`swipe.ts:160`). The notes say only the link popover is tested because the date popover doesn't exist yet. |
| AC-14 | met | Swipe and keys share `pager.go` to `step`, so the side effects are identical. |
| AC-15 | met | `follow` does nothing when `--motion` is 0 (`pager.svelte.ts:80`). `go` only steps, with no peek or animation (`pager.svelte.ts:98`). |
| AC-16 | met | `step` is synchronous and the peek page is rendered from the already-loaded store. The swipe-perf budget checks the commit time. |
| AC-17 | met | The keys and ‹ › call `pager.go(±1)` with the same slide, and reduced motion switches instantly. |

Edge cases:
- **A swipe during a running transition counts.** `go` calls `#rest()` first (`pager.svelte.ts:94`), so the running slide finishes at once and the new one starts.
- **A swipe while editing with the pointer elsewhere navigates.** The commit blurs the field, the same as a ‹ › click.
- **WKWebView back/forward swipe stays off.** I found no enabling code in the repo.
- **Shift+wheel and the Magic Mouse arrive as wheel events** and are handled the same way. Shift+wheel is a human check, as the spec says.

Non-goals: none implemented. There is no setting, no view-switch gesture, no multi-page skim, and no API, core or storage change.

Scope creep: the `Reveal` re-arm on every page change and the `Pager.follow` rAF peek both change behavior beyond the spec. Both are recorded in `settled.md:15-16` as user-approved, so I am not raising them. The `DayCell` `limit` prop is internal to the peek and not user-visible.

Deviations in `implementation-notes.md`: none change user-visible behavior without a settled decision.

No findings.

## Learnings candidates
- none
