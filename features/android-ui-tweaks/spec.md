# Android UI tweaks: priority fit, Day/Week switch, drag & drop, Today pill
Source: free text (user request 2026-12-23, after using the app on a OnePlus Nord4) · Size: small · Format: lean

## Problem
On the phone (OnePlus Nord4: 1240×2772 px, ~450 dpi, about 393 dp wide) four things look wrong:
1. In the task detail, the priority selector (None / Low / Medium / High) wraps "Medium" onto a second line.
2. The Day/Week switch (calendar-page glyphs in a ringed box) doesn't feel right.
3. Drag & drop in the task list (Day and Week) and of subtasks in the task detail doesn't look or feel
   right, and the two look different from each other (the subtask card has no shadow, its line no dot).
4. The "Today" chip on today's day heading in the Week view looks heavy; it should be a smaller, more
   rounded pill.

## Goals
- Priority labels fit on one line natively at the Nord4's width.
- A new Day/Week switch, chosen from several options with **new glyphs**, plus one option that shows just
  the letters **D / W**.
- A new drag look and feel, chosen again from the **earlier prototypes' drag options**
  (android-gestures, android-polish, android-calendar, android-details), applied to the task list and to
  subtasks in the detail alike.
- A smaller, fully rounded "Today" pill on the Week view's day heading.
- Design shows the alternatives in one interactive phone-sized prototype (play buttons for the drags);
  the user picks before the design gate.

## Non-goals
- No change to what a drop does: drop rules, nesting, unnesting, drops on other days and on the month grid,
  the core, the API and sync stay as they are.
- No change to how a drag starts (long-press anywhere on the row), to swipes, or to vibration (the lift
  buzz stays, nothing new vibrates).
- No gesture switches Day/Week; the switch stays two-way (Day / Week); the month grid still opens by
  tapping the date.
- The header's icon-only "Go to today" button stays as it is.
- The Mac app, the widget, other task-detail controls.

## Behavior

### Priority selector (task detail)
- Shows the four priorities None, Low, Medium, High in one row, each with its priority dot, one selected.
- At the Nord4's width (393 dp) and font scales 1.0, 1.15 and 1.3, every label shows its **full word on one
  line**, never wrapped, cut or ellipsized.
- Above font scale 1.3 (up to Android's maximum, 2.0), labels may switch to a short form (for example
  "Med"), but still never wrap onto a second line or get cut mid-glyph. TalkBack always reads the full
  priority name and the selection state.
- Tapping a priority selects it, as now.

### Day/Week switch
- A visible control, tappable with one tap, shows the current view (Day or Week) and switches it.
  Switching keeps the shown day's date, as now.
- Design may change its glyphs, shape, size and placement in the header; one of the options shows the
  letters D / W instead of glyphs.
- The header's line rule from android-polish still holds: no state is taller than Day for today at
  360 dp and font scale 1.5 with the sync entry shown.
- Each segment's touch target is at least 48 × 48 dp. TalkBack reads "Day view" / "Week view" with the
  selection state.

### Drag & drop (task list in Day and Week; subtasks in the task detail)
- The lifted card, its position relative to the finger, its motion, the dimming of the source row, the
  landing indicator and the nesting hint take the look and feel of the option the user picks at design.
- The subtask drag in the task detail uses the **same visual language** as the list's drag (card style,
  landing indicator), within the limits of a subtask list (no nesting, no other days).
- The android-polish landing rules still hold for both: the landing indicator is never under the lifted
  card or the thumb zone (a 48 dp circle centred on the touch point) for any frame; releasing drops exactly
  where the indicator shows; with no indicator, releasing changes nothing; the lifted card shows the
  task's title (at least its start); auto-scroll still reaches every gap.

### Today pill (Week view)
- Today's day heading in the Week view shows "Today" as a **pill**: fully rounded ends (corner radius =
  half its height), smaller than now (text smaller than 12 sp and height lower than today's chip), still
  readable in light and dark themes.
- It shows only on today's heading, as now, and the heading row is no taller than without it.

## Acceptance criteria
- **AC-1** Priority labels fit at the Nord4's width
  Given the task detail at 393 dp wide and font scale 1.0, 1.15 or 1.3
  When the priority selector is shown
  Then None, Low, Medium and High each show their full word on a single text line, not ellipsized, and all
  four segments sit in one row.
- **AC-2** Priority labels never wrap at large font
  Given the task detail at 393 dp wide and font scale 1.5 or 2.0
  When the priority selector is shown
  Then every label is a single text line, not cut (it may be a short form), the four segments sit in one
  row, and each segment's accessible name is the full priority name with its selected state.
- **AC-3** Choosing a priority still works
  Given the task detail of a task with priority None
  When the user taps Medium (by its full accessible name)
  Then Medium is the selected segment and the task's priority is Medium in the list.
- **AC-4** The Day/Week switch is one tap and named
  Given the Today screen in Day view
  When the user taps the Week segment of the switch
  Then the Week view shows the week of the shown day; tapping the Day segment returns to Day on the same
  date; the segments are announced "Day view" / "Week view" with their selection, and each has a touch
  target of at least 48 × 48 dp.
- **AC-5** The switch keeps the header's height
  Given 360 dp wide and font scale 1.5
  When the header shows Day or Week, for today or another day/week, with the sync entry
  Then the header is no taller than Day for today (android-polish AC-1 still passes).
- **AC-6** The switch has the chosen look
  Given the option chosen at the design gate (new glyphs, or the letters D / W)
  When the switch is shown in light and dark themes
  Then it matches the chosen option (human check on the Nord4 against the approved prototype).
- **AC-7** The Today pill is smaller and fully rounded
  Given the Week view of the current week
  When today's day heading is shown
  Then it shows a "Today" pill whose corner radius is half its height, whose text is smaller than 12 sp and
  whose height is lower than the previous chip's (12 sp text + 2 dp vertical padding); no other day's
  heading shows it; the heading is no taller than another day's heading.
- **AC-8** The list drag has the chosen look, and the landing stays visible
  Given a drag in the Day or Week list (reorder, nest, another day's section, a month cell)
  When the finger moves, holds still or auto-scrolls
  Then the lifted card and indicators follow the chosen option, and the android-polish landing ACs
  (indicator never under the card or the thumb zone, release lands where shown, title visible,
  auto-scroll reaches every gap) still pass.
- **AC-9** The subtask drag matches the list's drag
  Given a task with three subtasks open in the task detail
  When the user long-presses a subtask and drags it between the other two
  Then the lifted card and the landing indicator use the same style as the list's drag (shape, elevation,
  indicator marks), the indicator is never under the lifted card or the thumb zone, and releasing puts the
  subtask exactly where the indicator showed; released with no indicator, the order doesn't change.
- **AC-10** Drops behave as before
  Given the existing drag, drop, nesting and other-day behaviours (android-gestures, android-calendar,
  android-polish, android-details)
  When those features' acceptance and instrumented tests run
  Then they pass unchanged, except for assertions about the drag's look that this feature replaces.

## Edge cases & errors
- Larger **display size** setting on the Nord4 narrows the width (to about 360 dp): AC-2's rule (one line,
  short form allowed) applies there at every font scale; full words are guaranteed only at 393 dp ≤ 1.3.
- A task with collapsed subtasks lifted in the list: the card still shows how many subtasks move along
  (AC-8, from android-polish).
- A subtask list of one subtask: a drag has no other position; release changes nothing (AC-9).
- Reduced motion (animations off): the drag still shows the card and indicator, without glides (AC-8, AC-9).
- Light and dark themes: every changed control is checked in both (AC-6, AC-7).

## Open questions
None.
