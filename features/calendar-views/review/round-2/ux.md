## Reviewer: UX
## Scope checked
Round-2 diff 38ea198..HEAD. I read the UI changes: Hints.svelte, the CalendarGrid, TaskList, CommandBar and LinkPopover diffs, and the tokens.css `kbd` change. I compared them against the settled view-key and grid-key decisions. I did not run the app or any commands.
## Findings
### UX-1 [minor] Grid key hints leave out keys that work there
- Where: ui/src/lib/components/CalendarGrid.svelte:~121-137 (the `hints` list), compared with ui/src/lib/components/TaskList.svelte (the `HINTS` list)
- Rule: settled.md [spec] "every row key works as in the list"; consistent copy across views.
- Evidence: the list hints include `s` start, `⇧↵` notes and `l` link. The grid hints omit all three, although the row keys are shared. `n` new and `t` today appear only in the grid, which is correct. `L w m` view appears in both lists.
- Fix: optionally add `s` start, `⇧↵` notes and `l` link to the grid hints, or leave them out on purpose to keep the footer short. Neither choice is wrong.
## Learnings candidates
- none. The shared `kbd` style and the Hints component remove the duplicated key-hint markup that the round-1 list and grid footers carried. The settled view keys (`L`, `w`, `m`) show in both hint footers, and `reachable` correctly separates the filter preview count from the number of rows ↓/Enter can reach.
