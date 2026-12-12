# Hide the keyboard shortcuts behind a ? help icon
Source: https://github.com/nacx/dayplan/issues/57 · Size: small · Format: lean

## Problem
Every view (day list, week, month) ends in a footer of ~18 key hints. It is always on screen,
wraps into several lines, and is visual noise once the keys are learned (tenet: minimal).

## Goals
- The key hints are hidden by default in every view.
- A `?` help icon, always visible, reveals the current view's shortcuts on click, or with the `?` key.
- The revealed shortcuts are grouped by purpose and neatly aligned (key caps in one column, labels in the next).

## Non-goals
- Changing any shortcut or adding new ones other than `?` itself.
- Customising or rebinding keys; search within the shortcuts.
- Remembering the open state across launches.
- Documenting mouse/gesture interactions in the panel.

## Behavior
- Each view shows a small `?` icon button where it is always reachable without scrolling; no hint
  footer is shown.
- Clicking the icon, or pressing `?` while no text field has focus, opens the shortcuts panel for
  the current view. It lists exactly the shortcuts the footer lists today for that view (the month
  view's extra "⇧ ↑ ↓ week", the ← → label naming the view's step), plus `?` for "shortcuts",
  grouped under short headings by purpose, keys aligned in one column and labels in another.
- The panel is not modal: while it is open every other shortcut still acts on the view as usual,
  and the panel stays open. A click outside the panel closes it (and still acts on what it hits).
- It closes on Esc, `?`, a click on the icon, or a click outside the panel. Esc that closes the
  panel does nothing else.
- Switching view (L / w / m or the view tabs) closes it. Every launch starts with it closed.
- With focus in a text field (command bar, title edit, notes, new-task line), `?` types a `?`.
- The icon is a button with an accessible name ("Keyboard shortcuts") and an expanded/collapsed
  state; the panel's contents are readable by assistive tech while open.

## Acceptance criteria
- **AC-1** Hidden by default
  Given the app just launched, When the day list, week or month view is shown, Then no key hints
  are visible and a `?` help icon is visible without scrolling.
- **AC-2** Click reveals the current view's shortcuts
  Given the day list, When the user clicks the `?` icon, Then a panel shows every shortcut the
  day list supports (each key combination with its label, same set as the former footer) plus
  `?` "shortcuts", under group headings, with every key cell aligned in one column.
- **AC-3** Week and month content
  Given the week view, When the panel is opened, Then it lists the week's shortcuts and "← → week";
  Given the month view, Then it lists "⇧ ↑ ↓ week" and "← → month".
- **AC-4** `?` key toggles
  Given no text field has focus and the panel is closed, When the user presses `?`, Then the panel
  opens; When they press `?` again, Then it closes.
- **AC-5** `?` in a text field types
  Given focus is in the command bar (or a title/notes/new-task field), When the user presses `?`,
  Then a `?` is typed and the panel does not open.
- **AC-6** Dismissal
  Given the panel is open, When the user presses Esc, Then it closes and nothing else happens (an
  active filter, selection or priority filter is unchanged); When instead they click the icon or
  click outside the panel, Then it closes.
- **AC-7** Not modal
  Given the panel is open and a row is selected, When the user presses ↓ (or another shortcut),
  Then the action happens on the view and the panel stays open.
- **AC-8** View switch closes it
  Given the panel is open in the day list, When the user switches to week or month, Then the
  panel is closed in the new view.
- **AC-9** Accessible toggle
  Given any view, Then the `?` icon is a button named "Keyboard shortcuts" whose expanded state
  is false while closed and true while open.

## Edge cases & errors
- `?` is Shift+/ on US layouts; `/` alone still starts a filter (AC-4 uses the `?` character).
- Opening while a popover (status, reminder, repeat, link) is open: out of scope beyond AC-6's
  outside click; the design decides stacking.
- Narrow window: the panel must stay inside the window (design; covered by AC-2 being visible).
- No errors: purely client-side, no API involved.

## Open questions
None.
