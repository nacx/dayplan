## Reviewer: spec compliance (SPEC)
## Scope checked
I traced AC-1 to AC-13 and the edge cases through TaskRow.svelte, TaskList.svelte, CalendarGrid.svelte, App.svelte, PriorityCounter.svelte and priority.ts in the worktree. I also checked the non-goals, the deviations in implementation-notes.md against settled.md, and checks.md. checks.md shows lint, unit and acceptance tests, 147 e2e tests, `make check` and `make build` all green. I did not re-run anything.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | TaskRow.svelte places the dot (or the `.empty` ring) right after `button.check` on every non-editing row, before the title. Because the position is leading, the tag, carried, blocked and notes glyphs, wrapping and selection can't shift it. The e2e spec priority-marker.spec.ts covers it. |
| AC-2 | met | The same TaskRow is used in the wide and compact week columns. The old `{#if !editing && (full \|\| priority)}` gate is removed, so compact rows render the dot too. |
| AC-3 | met | Same row component. Compact month rows now always render the dot or ring. |
| AC-4 | met | The slot is a fixed column, so the title starts at the same x with or without a priority. |
| AC-5 | met | `.priority.empty circle` has a `--text-faint` stroke and no fill, and no opacity-0 rule remains. The old `.quiet` hover rule is replaced. |
| AC-6 | met | The click handler, `p` and Shift+P, and the `Priority: <level>` aria-label are unchanged. `.priority svg { pointer-events: none }` keeps clicks reaching the button. |
| AC-7 | met | While editing, `span.glyph.slot[aria-hidden]` takes the dot's place with the same outer box (padding 3 and margin -3, `flex: none`). The `.notes` padding-left was adjusted so it still lines up. |
| AC-8 | met | TaskList computes `priorityCounts(tasks)` over the filtered day list. priority.ts skips done tasks and `UNSPECIFIED`, and counts DOING as open. |
| AC-9 | met | CalendarGrid builds `periodUnique` as a Map keyed by id from `cells[].rows`. That is uncapped, so it includes tasks behind "+N more", and an echo is counted once. |
| AC-10 | met | `tasks` is `filter.matches` applied to the list, and the counter reads it. The grid's cell rows are filtered as well. |
| AC-11 | met | The counters are `$derived` from store state, so they update in place with no loading state. Undo goes through the same store. |
| AC-12 | met | PriorityCounter renders `{#if total > 0}`, and when it is shown all three levels appear, zeros included. |
| AC-13 | met | The counter has no tabindex and no handlers. Each level's aria-label is "N high priority open task(s)". The fill colours use `--priority-high`, `--priority-med` and `--priority-low`, the same tokens as the row dots, so they follow light and dark mode. |

## Findings
### SPEC-1 [minor] Counter group and tooltip go slightly beyond the spec
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/PriorityCounter.svelte:42-48
- Rule: scope creep check. The spec asks only for per-level accessible names.
- Evidence: the counter adds a `role="group"` with the label "Open tasks by priority", and a native `title` tooltip on each level. Both are small and quiet, and neither adds behaviour or options.
- Fix: none needed. If you want a strict reading, drop the `title`. Otherwise leave it as is.

### SPEC-2 [minor] The pointer-events rule and the `.notes` padding change are not in the spec
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/TaskRow.svelte (`.priority svg`, `.notes` padding-left)
- Rule: scope creep check.
- Evidence: both are forced by the leading-dot layout and are recorded in settled.md (the pointer-events one) and in the implementation notes. There is no user-visible behaviour change beyond the intended layout.
- Fix: none.

No non-goal was implemented: there is no filter or sort by priority, no API or core change, and no subtask or repeat glyph. The two deviations in the implementation notes are test bugs and are already in settled.md (the AC-5 blur and the `selectRow` walk), so neither is blocking.

## Learnings candidates
- none
