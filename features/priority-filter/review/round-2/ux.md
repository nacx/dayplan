## Reviewer: UX
## Scope checked
I read the round-2 diff (a82f709..HEAD) for the UI components `TaskList.svelte`, `CalendarGrid.svelte` and `CommandBar.svelte`, plus `docs/design.md`. I checked it against the spec's Esc, Keys, Accessibility and reminder-reveal behaviour and against settled.md. I did not run the app or the `--help` paths, because this change is a Web UI change with no CLI surface. I did not run the e2e suite.

## Findings
No findings.

- **Bar-side Esc.** `CommandBar` calls `onclear` on Esc when the bar is filtering or empty, and skips it when the bar holds new-task text. Both views pass `onclear={() => prio.clear()}`. This matches the round-1 entry in settled.md: Esc from a selected row clears everything in two presses. Esc on a new task's text only clears the text, so it can't wipe a filter by accident.
- **Key hint labels.** The footers in both views now read "filter priority" instead of "priority". This is clearer and is the same in the list and the grid. The footer wording now mirrors the "filter" label for `/`.
- **Reminder reveal.** The reveal doc comment was only re-wrapped.
- **Selection move-off.** `moveOff` now takes a function, so the rows are built only when a row is selected. This is an internal change with no visible effect.

## Learnings candidates
- none
