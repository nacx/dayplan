# Link tasks by click and color the link glyphs
Source: https://github.com/nacx/dayplan/issues/33 · Size: small · Format: lean

## Problem
Linking tasks (Blocked by / Depends on, from the dependencies feature) can only be started with the
`l` key, and only in the day list: a mouse user can't link at all, and the week/month views can't
link even from the keyboard. The row glyphs that show links are faint grey, so blocked tasks are
easy to miss.

## Goals
- Open the existing link popover by clicking the row's link glyph, one click from where the user is
  looking, without adding permanent chrome to rows at rest.
- The same click and the `l` key work in the day list **and** in week/month calendar cells.
- Color the two link glyph states so they stand out: **blocked** in a red family, **linked** in a
  second, non-red hue, each from its own semantic token with light and dark values.

## Non-goals
- Any change to the link model, the API, the popover's contents or behavior (kinds, filter,
  candidates, toggle-to-unlink, cycle rule), or the expanded row's links section.
- A third glyph state (telling soft links or "blocks/needed by" apart from other links).
- An "Add link" control in the expanded row.
- Showing link glyphs on unselected compact (month) rows, which stay glyph-free (calendar-views).
- Changing the priority dot, its colors, or the Dock badge.

## Behavior

### Glyph states (unchanged rules, new looks)
- Each row still shows at most one link glyph, wherever the link glyph shows today (full rows; in
  compact calendar rows only when selected):
  - **Blocked**: the task has at least one unfinished, non-deleted blocker. Same slashed-circle shape.
  - **Linked**: not blocked, and has any other live link (blocked by finished tasks, blocks, depends
    on, needed by). Same chain shape.
  - **None**: no live links. Nothing is shown at rest.
- Blocked is drawn in a red-family color from a new semantic token, distinct from `--priority-high`
  and `--error` in both light and dark themes. Linked is drawn in a second, non-red hue (not the
  priority amber or the accent orange) from its own token. Both meet readable contrast on the row,
  selected-row and hover backgrounds, in light and dark. Shape and accessible name still carry the
  meaning, so color is never the only cue. The exact shades are chosen in design from 3 prototype
  options.
- On a done row, the glyph's color is dimmed the same way the done row's priority dot is.

### Click entry point
- The link glyph is a button. Clicking it selects that row (if not selected) and opens the link
  popover anchored to the row, exactly as `l` does on that row.
- A row with no links shows a faint link glyph only while the row is hovered or selected (like the
  empty priority ring). Clicking it opens the popover the same way. Unselected compact rows show
  nothing, hovered or not.
- Clicking the glyph of the row whose popover is open closes the popover (it doesn't reopen).
  Clicking another row's glyph closes the open popover and opens one on that row.
- Clicking the glyph doesn't expand or collapse the row, start editing, or change the task.
- The glyph button stays out of the Tab order (like the other row glyph buttons). Its accessible
  name and tooltip say its state and that it links: blocked keeps the "Blocked by N task(s)" count,
  and the tooltip mentions the `l` key.
- Esc or a click outside closes the popover as today, returning focus to the row.

### Calendar views
- In week and month views, `l` with a task selected (not editing) opens the same link popover
  anchored to the selected row, and the glyph click works as in the day list. Linking, unlinking,
  undo and the glyph updates behave as in the day list. The popover closes when the selection moves,
  the row goes away or the period changes.
- The calendar's key hints list `l` → link, as the day list's do.

## Acceptance criteria
- **AC-1** Blocked glyph is colored
  Given task B blocks task A and B is unfinished, When the day list shows A, Then A's row shows the
  Blocked glyph in the blocked token's color, distinct from the high-priority dot's color, in light
  and in dark theme.
- **AC-2** Linked glyph is colored
  Given A depends on B (or A blocks B, or B's blocker is finished), When A's row is shown, Then it
  shows the Linked glyph in the linked token's color, which is neither the blocked, priority nor
  accent color, in light and in dark theme.
- **AC-3** Blocked wins
  Given A is blocked by unfinished B and also depends on C, When A's row is shown, Then exactly one
  link glyph shows, and it is Blocked.
- **AC-4** Not color alone
  Given a Blocked and a Linked row, Then their glyphs have different shapes and different accessible
  names ("Blocked…" / "Linked…"), and the blocked tooltip states the number of unfinished blockers.
- **AC-5** Done rows dim the glyph
  Given a done task that has a link, When its row is shown, Then its link glyph is dimmed like that
  row's priority dot.
- **AC-6** Click the glyph to open the popover
  Given A has a link and no row is selected, When the user clicks A's link glyph, Then A becomes the
  selected row and the link popover opens anchored to A, with the same contents as pressing `l`.
- **AC-7** Hidden glyph on unlinked rows
  Given task A has no links, When A's row is neither hovered nor selected, Then no link glyph is
  visible; When the row is hovered or selected, Then a faint link glyph is visible, and clicking it
  opens the link popover on A.
- **AC-8** Link by mouse end to end
  Given A has no links, When the user clicks A's link glyph, picks "Blocked by", and clicks unfinished
  task B in the candidates, Then A is blocked by B and A's row shows the Blocked glyph without a reload,
  and one undo removes the link.
- **AC-9** Click again closes
  Given the link popover is open on A, When the user clicks A's link glyph, Then the popover is closed
  and stays closed; When the user then clicks B's glyph, Then the popover opens on B (B selected).
- **AC-10** Glyph click has no side effects
  Given A is collapsed and not being edited, When the user clicks A's link glyph, Then A doesn't expand,
  doesn't enter title editing, and its status, priority and title are unchanged.
- **AC-11** Keyboard flow unchanged
  Given A is selected in the day list, When the user presses `l`, links a task and presses Esc, Then the
  popover behaves as before and focus and selection return to A.
- **AC-12** `l` in the calendar
  Given the week view (and, separately, the month view) with task A selected, When the user presses `l`,
  Then the link popover opens anchored to A; choosing B links them and A's glyph updates in place.
- **AC-13** Glyph click in the calendar
  Given the week view with linked task A in a cell, When the user clicks A's link glyph, Then A is
  selected and the link popover opens on A.
- **AC-14** Compact rows stay clean
  Given the month view with linked, unselected task A in a compact cell row, When the row is hovered or
  not, Then no link glyph is shown; When A is selected, Then its glyph shows and can be clicked.
- **AC-15** Calendar popover closes with its row
  Given the link popover is open on A in a calendar view, When A goes away (deleted by another client)
  or the period changes, Then the popover closes. (Revised in build: no view moves the selection on a
  remote delete, and while the popover is open a press elsewhere closes it first.)
- **AC-16** Calendar hints
  Given the week or month view, Then the key hints include `l` → link.
- **AC-17** Tokens in both themes
  Given light and dark themes, Then the blocked and linked glyph colors come from named tokens defined
  for both themes, and each has at least 3:1 contrast against the row, selected-row and hover backgrounds.

## Edge cases & errors
- Clicking a glyph while editing another row's title: the edit ends as any row click ends it today,
  then the popover opens on the clicked row → AC-6.
- Clicking a glyph while the popover is open on another row → AC-9.
- The linked task gets deleted while its glyph is shown: the glyph updates per the existing rules
  (links to deleted tasks hidden) → covered by dependencies ACs; unchanged.
- A row turns from blocked to linked when its last blocker is completed: the glyph and color change in
  place → AC-1/AC-2 (existing derived-state rule).
- Link/unlink failures: handled by the existing optimistic flow and error notice; unchanged.
- `L` (Shift+l) still switches to the list view in the calendar; only plain `l` links → AC-12.

## Open questions
None.
