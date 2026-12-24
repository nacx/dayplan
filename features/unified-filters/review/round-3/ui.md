## Reviewer: UI
## Scope checked
I read the round-3 diff for `ui/src/App.svelte`, `FilterStrip.svelte` and `FilterStrip.test.ts`. I checked the new `.filters` toggle against the header's existing button reset, `.step` icon buttons and `.head` wrapping in `App.svelte`, and against `settled.md` (the post-review decisions on the hidden strip). I didn't run any tests. The Android Compose files and the docs were outside UI scope.
## Findings
### UI-1 [minor] FilterStrip header comment is over-long
- Where: /Users/nacx/src/git-worktrees/dayplan-unified-filters/ui/src/lib/components/FilterStrip.svelte:19
- Rule: the project's formatting style (comment line length), which the other comments in this file follow.
- Evidence: the edited sentence "and Clear (disabled while nothing is selected). App shows it only when its filter icon is on. One click per value; Esc on the rows clears it too." sits on one line, well over the wrapped width of the neighbouring comment lines.
- Fix: re-wrap the comment to about 100 columns.
## Learnings candidates
- none

The other UI checks found nothing:
- The new filter toggle reuses the header's `button` reset, hover and focus styles and the `--accent`, `--surface-selected`, `--text-muted` and `--text-xs` tokens. Its 22px height and svg sizing match the `.step` icon buttons.
- The header's `flex-wrap` keeps it usable at narrow widths.
- The `.filters.on` and `[aria-pressed]` rules take precedence over `button:hover`, so the accent and pressed states hold on hover.
- A hidden strip with an active filter is signalled by the accented icon and the count, which matches the settled decision.
- Clear is now always rendered and disabled when no filter is on. The disabled state is dimmed and has no hover effect, and the unit test covers the disabled and enabled states.
- No new component or library was added.
