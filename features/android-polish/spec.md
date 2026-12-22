# Android header, drag landing and Day/Week switch polish
Source: user polish requests after using android-calendar on the Nord 4 (split from android-details) · Size: medium · Format: lean

## Problem
After using the calendar build on the phone, the user found three rough spots on the Today screen:
1. **The header grows.** When another day or week is shown, the "Today" pill and the ‹ › buttons don't fit
   beside the date, so they wrap onto an extra line and the header jumps in height.
2. **You can't see where a dragged task will land.** The lifted card is drawn right where the target is
   read, and the thumb sits there too. So the insertion line, the "Subtask of" target, the week section and
   the month cell are hidden under the card or the finger.
3. **The "Day · Week" text tabs** (calendar option B) don't feel right, and they take a row of their own.

## Goals
- At narrow width and large text, the header never takes more height than it does on Day for today,
  in every state.
- During any drag, the landing spot is always visible: not under the lifted card and not under the thumb.
- A better Day/Week switch, chosen from several visual alternatives.
- Design shows **3+ visual alternatives for each of the three items** in one interactive phone-sized
  prototype, with play buttons for drags. The user picks or mixes them, and a combined prototype is approved
  before the design gate. The alternatives stay consistent with the approved calendar prototype.

## Non-goals
- No new vibration. Nothing vibrates when the landing spot changes. The lift buzz and the swipe-arm tick
  stay as they are.
- No gesture switches Day/Week (no pinch, no header swipe). The view switch stays two-way: Day and Week.
  The month grid still opens by tapping the date.
- No change to what a drop does (drop rules, the core, the API, sync). Only how the drag is shown changes.
- The task detail (android-details), the Mac app, the widget, end-to-end encryption, the cloud worker.

## Behavior

### Header
- The header contains:
  - the context line;
  - the date or range label (tapping it opens or closes the month grid);
  - ‹ ›;
  - the Today control, when shown;
  - the sync entry;
  - the Day/Week switch;
  - the counts.
- Design may move, shrink or combine these elements, for example:
  - a smaller Today pill, an icon-only Today control, or the Today control next to the sync glyph;
  - the Day/Week switch inside an existing header row.
- When the Today control shows doesn't change: away from today or this week, or the grid paged away from
  today's month. What it does doesn't change either.
- The visible date may use a shorter form (for example "Wed 30 Dec"). It is never cut mid-word or
  ellipsized. Its spoken label still gives the full date.
- The reference height is the header's height on **Day for today at 360 dp wide and font scale 1.5,
  with the sync entry shown**. No state is taller than that.

### Drag landing
- Every drag shows a **landing indicator** for its current target. The indicator is one of:
  - the insertion line (reordering, or unnesting into a gap);
  - the "Subtask of X" hint plus the target row's tint (nesting);
  - the indicator for another day's section in Week (a gap line, or the highlighted heading for the end of
    that day);
  - the highlighted month cell.
- The indicator is never under the **lifted card** or under the **thumb zone** (a 48 dp circle centred on
  the touch point), for every frame of the drag. This holds while moving, while holding still, and while
  auto-scrolling.
- Design may:
  - show the lifted card offset from the finger, or shrink it to a compact chip;
  - read the target at a point offset from the finger;
  - for a task with subtasks, show only the parent with a subtask count (all of its subtasks still move);
  - add a words label of the target at a fixed place;
  - keep or replace android-calendar's nesting tab.
- **What you see is what you get**: releasing drops the task exactly where the indicator showed. With no
  indicator, releasing changes nothing.
- The lifted card always shows the task's title (at least its start). If subtasks are collapsed, it also
  shows how many move along.
- Auto-scroll near the list's top and bottom edges keeps working. Every list position can still be reached,
  including the first gap and the last gap.

### Day/Week switch
- A visible, tappable control in the header shows the current view (Day or Week) and switches it with one
  tap. Switching keeps the shown day's date, as now.
- TalkBack reads it as "Day view" / "Week view" with its selection state.

## Acceptance criteria

### Header
- **AC-1** The header never grows
  Given a 360 dp wide screen at font scale 1.5 with the sync entry shown, and the header height H measured on
  Day for today, When the header shows each of the states below, Then the header height is ≤ H (within 1 dp).
  The states are:
  - Day on a weekday away from today in the same year (Today control shown);
  - Day on a date in another year (for example 5 February 2027);
  - Week on this week;
  - Week on another week, including a cross-year week (28 Dec – 3 Jan);
  - Day with the grid open on today's month;
  - Day and Week with the grid paged to another month (Today control shown).

  The same holds at the default font scale on a 411 dp wide screen.
- **AC-2** The date label is whole and uncovered
  In every state of AC-1, Then the date/range label shows its full text: it is not ellipsized, not broken
  mid-word, and not clipped. Its bounds overlap no other header control (Today control, ‹ ›, sync entry,
  Day/Week switch, counts). Each tappable header control has a touch target of at least 48 × 48 dp.
- **AC-3** The Today control works and is named
  Given Day on 30 December (today is 22 December 2026), When the Today control is tapped, Then Day shows
  today and the Today control is gone. The same applies to Week on another week (back to this week), and to
  the grid paged to February 2027 (back to December 2026, with the grid still open). Given TalkBack, Then the
  control reads as a button "Go to today".
- **AC-4** The date's spoken label is complete
  Given TalkBack and Day on a day whose visible date uses a shorter form, Then the date button's spoken
  label contains the full weekday, day, month and (when not the current year) the year, and still reads
  "Show month" / "Hide month".

### Drag landing
- **AC-5** Reordering: the line is visible and is where it lands
  Given Day with top-level tasks A, B, C, D, When D is lifted and moved so that the target is the gap
  between A and B, and held there for 1 s, Then the insertion line is displayed. For every frame from the
  lift to the release, the line intersects neither the lifted card nor the thumb zone. When D is
  released, Then the order is A, D, B, C. The same holds for moving A down to the gap between C and D, and
  for touches near the list's left edge and near its right edge.
- **AC-6** Nesting: the hint and the target are visible
  Given top-level tasks A and B, When B is lifted and held over A's nesting zone, in Day and again in
  Week, Then the "Subtask of A" hint is displayed and row A shows the nesting tint. For every frame
  while the zone is active, neither the hint nor row A's tinted area intersects the lifted card or the thumb
  zone. When B is released, Then B is a subtask of A. When the finger moves back to a gap first, Then the
  hint is gone. This supersedes android-calendar AC-21.
- **AC-7** Another day in Week: the landing spot is visible
  Given Week with Thursday holding tasks P, Q, When a Monday task M is lifted and moved so that the target is
  the gap between P and Q, Then that gap's line is displayed. When the target is moved to Friday's
  heading (the end of Friday), Then Friday's end indicator is displayed. For every frame, the current
  indicator intersects neither the lifted card nor the thumb zone. Releasing on each target puts M there
  (Thursday P, M, Q; or the end of Friday).
- **AC-8** Month cell: the highlighted cell is visible
  Given Day on today with the grid open, When task A is lifted and moved so that the target is the 30th's
  cell, Then that cell is highlighted. For every frame while it is the target, the highlighted cell
  intersects neither the lifted card nor the thumb zone. When A is released, Then A is on the 30th, as in
  android-calendar AC-17.
- **AC-9** Edges and auto-scroll keep the landing visible
  Given Day with 40 tasks (more than one screen), When a task is dragged to the list's bottom edge,
  Then the list auto-scrolls. A drop into the last gap puts the task last, and a drop into the first gap
  (after scrolling back up) puts it first. In both, the indicator intersects neither the lifted card
  nor the thumb zone in any frame, including the frames while scrolling.
- **AC-10** No indicator means no change
  Given a drag, When it is released where no indicator is shown (outside the list, over the task's own
  position, or a completed task over another day), Then nothing changes. The existing invalid-drop
  behaviour (android-gestures AC-20, android-calendar AC-9 and AC-17) still holds.
- **AC-11** The lifted card says what moves
  Given task T, titled "Call the dentist about the appointment", with subtasks T1 and T2, When T is lifted,
  Then the lifted card shows the start of T's title. If the subtask rows aren't shown on the card, it shows
  that 2 subtasks move with it. When T is dropped elsewhere, Then T1 and T2 move with it, as now.
- **AC-12** Vibration is unchanged
  Given system touch feedback on, When a row is lifted, Then one long-press vibration fires, as now. When the
  target changes during the drag (gap, nesting, another day, month cell), Then no vibration fires. When a
  row swipe passes its action point, Then the existing tick fires.

### Day/Week switch
- **AC-13** A visible one-tap switch
  Given Day on 30 December, When the Day/Week control's Week choice is tapped once, Then Week shows the week
  of 30 December. When Day is tapped, Then Day shows 30 December again. The control shows which view is
  current, in every header state of AC-1.
- **AC-14** No gesture switches the view
  Given Day, When a pinch is made on the list, or a long fast horizontal swipe is made on the header, Then
  the view stays Day and the shown day doesn't change (android-calendar AC-19 still holds).
- **AC-15** TalkBack
  Given TalkBack, Then:
  - the switch reads "Day view" / "Week view" with its selection state (android-calendar AC-22 still holds);
  - the Today control reads "Go to today";
  - during a drag, the existing TalkBack move actions are unchanged.

### Cross-cutting
- **AC-16** Reduced motion
  Given "Remove animations" on, When a row is lifted (including any shrink or offset of the card), the
  target changes, the Day/Week view is switched, or the Today control appears, Then each change shows with
  no animation.
- **AC-17** Speed is unchanged
  Given ~1,000 tasks of which ~500 carry into today, on the benchmark build, Then:
  - dragging through the current week's ~500 rows stays ≤ 3 % janky frames on the AVD;
  - a drop still composes its result within the next frame (≤ 16.7 ms, timed in-app with EditTiming);
  - switching Day ↔ Week still shows its result within 100 ms end to end.

  The Nord 4's ≤ 1 % janky frames is a human check.

## Edge cases & errors
- **A long title on the lifted card**: shows its start, never pushes the indicator under itself (AC-11, AC-5).
- **A task with many subtasks** (a tall block): the landing rules still hold (AC-11). Design picks the
  compact form or another way to keep the block off the indicator.
- **Targets at the screen's top**: the first row under the header, or a month cell in the grid's top row,
  where an offset card has little room above. The indicator still stays clear (AC-7, AC-8, AC-9). The card
  may change side or shrink.
- **Targets at the screen's bottom**: the last row near the navigation bar. Covered by AC-9.
- **Left-handed or right-edge touches**: the thumb zone is centred on the touch point, wherever it is. The
  rules hold for a touch at either edge of the list (tested in AC-5 with the grab point near the right edge,
  where the nesting zone is).
- **The dragged task is deleted or changed by a sync mid-drag**: unchanged from android-gestures.
- **Font scale above 1.5, or screens narrower than 360 dp**: not covered by AC-1. The header may grow there,
  but the label stays whole (best effort, no test).
- **Landscape**: not a target. Same rules, no test.

## Open questions
- None. The visual form of each item (Today control, lifted card, landing indicator, Day/Week control) is
  chosen in the design prototype (3+ options per item).
