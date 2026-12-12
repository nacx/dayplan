## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec, settled and implementation-notes, then the full UI diff for d0e8f45..HEAD: TaskRow, PriorityCounter, TaskList, CalendarGrid, App, priority.ts, phase.ts and the store re-export. I traced the entrypoints to the rendered outcomes. I did not run any commands and did not re-run the checks. I rely on the implementer's report of 147/147 e2e. checks.md did not exist when I looked.

AC | verdict | evidence
--- | --- | ---
AC-1 | met | The dot is a fixed `.glyph` column straight after the check on every row (TaskRow.svelte ~335-352), before the title and the other glyphs. Rows without a priority render the `.empty` ring in the same slot. e2e covers it.
AC-2 | met | The same TaskRow is used in compact and wide week columns, and the dot now renders on every non-editing row (the old `full ||` condition is gone).
AC-3 | met | Same mechanism as AC-2 in month cells.
AC-4 | met | Dot and slot have the same box (`.glyph` width/height, plus the shared padding and margin rule), so titles start at the same x.
AC-5 | met | `.priority.empty circle` has a `--text-faint` stroke and no opacity-0 rule. The `quiet` class is removed from the dot.
AC-6 | met | The handlers are untouched. The aria-label is still `Priority: <level>`. Done rows keep the 0.5 opacity (`.row.done .priority:not(.empty)`).
AC-7 | met | While editing, `span.glyph.slot[aria-hidden]` (flex: none, same outer box) replaces the dot, and no priority button is rendered.
AC-8 | met | `priorityCounts(tasks)` skips done tasks and unspecified priority. TaskList passes the filtered day list, which includes carried-over tasks.
AC-9 | met | CalendarGrid `periodUnique` is a Map keyed by task id over the uncapped `cells[].rows` (CalendarGrid.svelte ~125). Echoes are counted once, and tasks behind "+N more" are included.
AC-10 | met | TaskList counts `tasks`, which is already filtered; CalendarGrid counts filtered rows.
AC-11 | met | The counts are `$derived` from the store, so they update in place with no loading state.
AC-12 | met | `{#if total > 0}` hides the counter. All three levels render, 0 included.
AC-13 | met | The component is a span with no tabindex or handlers, and `cursor: default`. Each level has `role=img` and an aria-label such as "2 high priority open tasks". The fill uses the same `--priority-*` tokens as the dots.

Non-goals: none implemented. Priority levels, colours, the `p`/Shift+P/click behaviour, filtering and sorting, the API and subtasks are all unchanged. The spec says no repeat glyph is added, and none was.
Settled decisions: the leading dot is option 1, the counter sits after the count or the day nav, and the empty ring is always visible. All match settled.md. The pointer-events fix and the test-helper fixes are recorded in settled.md.
Deviations in implementation-notes.md: both acceptance-spec bugs were fixed in round 1 and are settled. No unsettled change to user-visible behaviour.

## Findings
No blocking or major findings.

### SPEC-1 [minor] Counter group label and tooltips are unspecified extras
- Where: ui/src/lib/components/PriorityCounter.svelte (the `role="group"` aria-label "Open tasks by priority", and `title` on each level)
- Rule: Scope creep check. The spec only asks for per-level accessible names.
- Evidence: The group label and the hover tooltips are small additions that nobody asked for. They are non-interactive and harmless.
- Fix: Keep them. The tooltip matches the existing glyph pattern. No action needed unless the user wants a stricter reading of the spec.

## Learnings candidates
- none
