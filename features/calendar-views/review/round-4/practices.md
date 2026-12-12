## Reviewer: PRAC (correctness & best practices)
## Scope checked
I reviewed the round-3 fix diff a0a5b8f..HEAD: CalendarGrid.svelte (weekday row `--sticky-top`), ScrollRegion.svelte (`scroll-padding-top`), the drag helper refactor in calendar-drag.spec.ts, and the new month test in calendar-views.spec.ts. I checked the diff against the typescript stack review checklist, settled.md and round-4 checks.md (lint, test, build and e2e all exit 0, 125 e2e passed), so I didn't re-run them. I also checked how rows get scrolled into view. TaskRow uses `row.focus()` and DayCell uses `scrollIntoView({block:"nearest"})`, and both respect `scroll-padding-top`, so the fix covers both paths. I looked for child-combinator selectors that Svelte's `display: contents` CSS-prop wrapper (the element added when a component is given a `--custom-property`) would break. There are none: `REGION` lookups use `[data-region]`/`closest`. Global styles set no `line-height`.

## Findings
### PRAC-1 [minor] The 17px weekday-row height relies on the font's default line height
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte:580 and :655-662
- Rule: Simplification / robustness. A hard-coded size that only works because of font metrics nothing in the code pins down.
- Evidence: `.weekday` is `font-size: 11px` with no `line-height` set in tokens or global styles, so it uses `normal`. With the system font that comes to about 13px, and adding `padding-bottom: var(--space-1)` (4px) gives 17px. The diff now forces `box-sizing: border-box; height: var(--sticky-top)` with `--sticky-top="17px"`. If the font or text rendering changes the line box (a different system font version, larger text, a font fallback), the text box no longer matches the fixed 17px. The label then spills past the opaque sticky background, rows scrolling under it show through by a pixel or two, and `scroll-padding-top` no longer matches the visible header. Nothing breaks today: e2e passes on the current font.
- Fix: Set `line-height: 13px` (or a token) on `.weekday, .corner` so that 13 + 4 = 17 holds for sure, and say so in the comment next to `--sticky-top`.

No bugs found. The test helper refactor (`pointOf`/`press`/`moveTo`) keeps the old behaviour. The one change is that `dropAt` now moves in 12 steps instead of 8, which is harmless. The duplicated point calculation that `holdAtBottom`/`dropAt` used to have is gone. The new month test checks the right condition (row top at or below the weekday row bottom), and its `scrolled` guard stops it from passing without anything actually scrolling.

## Learnings candidates
- none
