## Reviewer: UX
## Scope checked
I read the diff for `RepeatPopover.svelte`, `TaskRow.svelte`, `TaskList.svelte` and `CalendarGrid.svelte`, the `SetRecurrence` and `StopRecurrence` handlers in `server.go`, and `spec.md` and `settled.md`. I compared the popover's keyboard, focus and ARIA behaviour with the spec's popover section and with the existing link popover and `Popover.svelte`. I did not run the app or `--help` (this is a web UI plus API change, with no CLI).

Spec conformance:
- The six kinds, with keys 1–6, are all there. Daily and Weekdays apply at once; 3–6 open an inline editor with a Set ↵ button.
- `s` stops the series and Esc closes the popover. Focus returns to the row through `Popover`.
- The quiet glyph button, the always-visible `↻ label` button, the compact glyph-only row and the subtask and completed-task guards match AC-18 to AC-24.
- Keyboard handling is sound: roving tabindex on the radios, Tab trapped inside the popover, no keys leaking to the list, and IME composition handled.
- The ARIA is appropriate: `radiogroup` and `radio` with `aria-checked`, `aria-pressed` day toggles with full day names, and labelled inputs.

## Findings
### UX-1 [minor] An out-of-range number in the editor disables Set with no explanation
- Where: `ui/src/lib/components/RepeatPopover.svelte:118-136`, `:212-216`, `:336`
- Rule: Web UI checklist: "Validation messages sit inline next to their fields". The field bounds (1–365, 1–52, 1–31) come from the spec.
- Evidence: Typing `0`, an empty field, `400` for weeks, or `32` for the monthly day makes `draft` null. The Set button greys out and Enter does nothing. Nothing says why or states the allowed range. The same happens when no weekday is selected: Set is disabled and nothing says to pick a day.
- Fix: Show a small inline hint next to the editor, for example "1–365", or turn the field border to the error colour while invalid. Alternatively, clamp the value to its bounds on blur or on Set, as the `step()` buttons already do. If the author considers the disabled button enough, record it in `settled.md`.

### UX-2 [minor] The stepper and number-field labels are vague for screen readers
- Where: `ui/src/lib/components/RepeatPopover.svelte:307`, `:320`, `:326`
- Rule: Web UI accessibility checklist: labels.
- Evidence: The labels are "One less", "One more" and "Every how many". They don't say what is being changed, so they are ambiguous out of context. The Daily and Weekly labels are fine.
- Fix: Name them after the unit: "Fewer days" / "More days" and "Days between repeats", with weeks in the weeks editor.

## Learnings candidates
- none
