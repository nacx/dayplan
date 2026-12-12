# Open notes by clicking the notes icon
Source: https://github.com/nacx/dayplan/issues/31 · Size: small · Format: lean

## Problem
A task row that has notes shows a small notes glyph next to its title. The glyph looks like the way into the notes, but clicking it only selects the row. The notes open only from the disclosure chevron at the right end of the row (or with Shift+Enter), which users don't find intuitive.

## Goals
- Clicking the notes glyph opens the row's notes in place, with the same toggle behaviour as the disclosure chevron.
- The glyph shows that it can be clicked (hover affordance, accessible name), without getting louder at rest.
- The same behaviour applies wherever the glyph is shown: the day list and the week/month views.

## Non-goals
- No "add notes" affordance on rows without notes: they still show no notes glyph.
- No change to the disclosure chevron, Shift+Enter, Esc, the notes editor, autosave, or the expanded row's content (rendering of notes is #17, subtasks #8).
- No change to when the glyph is shown (for example, notes that are only whitespace still show it; compact calendar rows still show it only when selected).
- The glyph does not become a Tab stop; keyboard users keep Shift+Enter.

## Behaviour
- A click on the notes glyph does exactly what a click on the disclosure does: it selects the row and toggles its expansion. Expanding shows the notes and puts the caret in them; collapsing saves the notes and returns focus to the row. Only one row is expanded at a time, as today.
- The click never starts editing the title or changes any task field.
- The glyph is exposed as a button with an accessible name that differs from the disclosure's ("Notes"), and it reports its expanded state. Design picks the exact name and the hover/tooltip treatment.
- In the week/month views the glyph behaves the same wherever it is rendered: in the wide (focused) week column, and on a compact row once it is selected.

## Acceptance criteria
- **AC-1** Click the glyph to open the notes
  Given a day list with a task that has notes, and the row collapsed
  When the user clicks the row's notes glyph
  Then the row is selected and expanded, the notes editor shows the task's notes, and the caret is in the notes editor.
- **AC-2** Click the glyph again to close the notes
  Given a task whose row was expanded by clicking its notes glyph, and the user typed more text in the notes
  When the user clicks the notes glyph again
  Then the row collapses, and the edited notes are saved (they survive a reload).
- **AC-3** Only one row stays expanded
  Given two tasks with notes, the first row expanded
  When the user clicks the second row's notes glyph
  Then the second row is selected and expanded with the caret in its notes, and the first row is collapsed.
- **AC-4** The click doesn't edit the task
  Given a task with notes
  When the user clicks its notes glyph
  Then the title is not put in edit mode, and the task's title, status, priority and day are unchanged.
- **AC-5** The glyph says what it does
  Given a task with notes
  Then its notes glyph is exposed as a button with an accessible name different from the disclosure's, reporting expanded = false when collapsed and expanded = true after it is clicked.
- **AC-6** Same behaviour in the week and month views
  Given the week view with a task that has notes in the focused (wide) day column, and the month view with a selected task that has notes
  When the user clicks that row's notes glyph
  Then the row expands with the caret in its notes, and a second click collapses it, as in AC-1 and AC-2.
- **AC-7** Existing ways in still work
  Given a task with notes
  When the user uses the disclosure chevron, or Shift+Enter on the selected row, and Esc in the notes
  Then they expand and collapse the row as before.

## Edge cases & errors
- Rows without notes: no glyph, nothing to click (non-goal; unchanged).
- Compact, unselected calendar rows: the glyph isn't rendered, so a click there selects the row as today (non-goal; unchanged). AC-6 covers the selected case.
- Clicking the glyph while the row's title is being edited: the title edit is committed (as any click outside the title does today), then AC-1 applies.
- A click right after dragging a row is ignored, as for the rest of the row (unchanged).
- No error states: the action is local UI state; saving the notes uses the existing autosave.

## Open questions
None.
