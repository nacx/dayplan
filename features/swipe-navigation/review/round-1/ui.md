## Reviewer: UI
## Scope checked
I read the diff range for ui/src: PageTrack.svelte, App.svelte, CalendarGrid.svelte, DayCell.svelte and TaskList.svelte. I checked them against the abstractions.md UI components catalogue and the existing components in ui/src/lib/components. I also grepped pager.svelte.ts for hard-coded values. I did not run the app or any tests, and I did not review the gesture code in swipe.ts.
## Findings
### UI-1 [minor] The peek of an empty day shows no empty state
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/TaskList.svelte, the `page` snippet (the `dir === 0` branch renders `.empty`, the peek branch doesn't)
- Rule: UI checklist item 5, visual states are consistent. The live list shows "Nothing planned for X", but its peek shows nothing.
- Evidence: I'm inferring this from the code, not from running it. While paging in the list view, the incoming empty day slides in as a blank area. The "Nothing planned…" text only appears once the page settles, so it pops in at the end of the slide.
- Fix: Render the same `.empty` paragraph in the peek branch, using `peekDay` for the wording. This is polish only. Confirm it in the running app before changing anything.
## Learnings candidates
- abstractions.md UI components has no entries for `PageTrack` (ui/src/lib/components/PageTrack.svelte) or `Pager` (ui/src/lib/pager.svelte.ts). `PageTrack` should be listed as the one wrapper for paged view content.

No blocking or major findings.
- **Component reuse:** `PageTrack` is new, but nothing in the UI tree covers it. `DayCell`, `TaskRow`, `ScrollRegion` and `Popover` are reused. The inert peek reuses the real renderers instead of copying them.
- **Design system:** `PageTrack` uses the `--space-1` token and has no hard-coded colors. I saw no other hard-coded visual values in the diff, apart from the existing `--sticky-top="17px"` the month view already had.
- **Layout:** the clip is x-only, the track bleeds `--space-1` past its parent, and the track keeps the live page's height.
- **Conventions:** the peek is `inert` and `aria-hidden`.
