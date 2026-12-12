## Reviewer: UX
## Scope checked
I read the spec, `settled.md` and the checks file. I read the full diff of `ui/src/lib/components/StatusMenu.svelte` and `ui/src/lib/components/TaskRow.svelte`, the `StatusGlyph` and `status.ts` changes, and the Status entry in `docs/design.md`. I did not run the app or any commands: checks.md already records `make check`, `make lint`, `make test` and the e2e run (the only failures were the two known `@perf` flakes).

I looked at four areas:
- Picker keys and focus: the 1–7 keys, Tab, and Esc/Enter on the note line.
- The row's tag and note, including tooltip and accessible description.
- The expanded status line.
- Consistency with the existing waiting-status and link-popover patterns.

## Findings
### UX-1 [minor] The full note is not reachable by keyboard focus on the status tag
- Where: `ui/src/lib/components/TaskRow.svelte:721-748`
- Rule: AC-17 ("hovers or focuses its status tag"). The same `tabindex="-1"` pattern already existed for the waiting tag.
- Evidence: The In progress tag is a non-focusable `<span>` that carries `aria-description`. The waiting and Blocked tags and the note button all have `tabindex="-1"`. A keyboard-only user never lands on them, so the tooltip never appears. A screen reader reads the description only if the task row's accessible tree exposes it. Expanding the row (Shift+Enter) does show the whole note in an input, so the content is still reachable, but that is not "focus the tag".
- Fix: I'm not certain this is a real problem, because it follows the existing pattern. To confirm, check with VoiceOver whether the description is read when the row is focused. If it isn't, add the note to the row's own `aria-description`, or accept the current behaviour and note it in the design.

### UX-2 [minor] The picker's footer hints stay the same while the note line has focus
- Where: `ui/src/lib/components/StatusMenu.svelte:171-176`
- Rule: Consistency with the other popovers, whose key hints match their current mode.
- Evidence: The footer always reads "1–7 pick · ⇥ note · ↩ save · esc close". While the note line has focus, 1–7 types into the note and Tab goes back to the list. When Blocked is staged, "esc close" actually applies Blocked with no note (AC-2, settled). The hints don't show this.
- Fix: Optional. Switch the hints while the note line has focus, for example "⇥ list · ↩ save · esc apply" when Blocked is staged.

## Learnings candidates
- none
