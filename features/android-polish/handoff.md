# Handoff: android-polish

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).
Split out of `android-details` on 2026-12-22 (user: polish first, detail after). See `settled.md` for answers already given.

## Source (user request, after using android-calendar on the Nord 4)
The user wants **several design alternatives** for each of these in the prototype, not one fix:
1. **"Today" button too big.** It makes the header wrap onto multiple lines; the user dislikes that. Alternatives
   should include a smaller pill, an icon-only control, and moving it up next to the sync glyph — the header must
   stay on its current line count whatever day/week/month is shown (settled: never more lines than Day-on-today,
   at 360 dp / font 1.5; shorter date form allowed). AC + device test at narrow width / large font.
2. **Drag & drop: can't see where the task lands.** The lifted row covers the target, whether dropping onto a day in
   the calendar (week sections / month cells), nesting as a subtask, or reordering between rows. Redesign the drag
   so the landing spot is always visible (ideas: offset the lifted row away from the finger, shrink it to a compact
   chip while dragging, a persistent target label at a fixed place, auto-scroll margins, haptic tick per target
   change). Cover all three drop kinds; keep android-calendar's nesting tab only if it still fits. ACs + device
   tests that the drop target indicator is displayed and not covered by the lifted row.
3. **Day/Week switch.** The user isn't fully satisfied with calendar's "Day · Week" text tabs (option B). Show
   alternatives (e.g. segmented control, header dropdown, icon toggle, swipe/pinch, placing it in the header row).
   Settled: stays two-way Day/Week; month grid still opens from the date.

## Open with the user
- **Haptics**: the user didn't know what a "haptic tick" is. Explain plainly (a very short, light vibration felt in
  the hand when the landing spot changes; nothing visual; silent when system touch feedback is off) and ask again
  (yes / no / defer to device trial during build). A laptop prototype can't demo it.

## UI design rule (user preference)
Present **3+ visual design options per item in one interactive HTML prototype** (phone-sized, drag working, play
buttons for gestures), let the user pick (mixing fine → combined prototype approved before the design gate). Stay
consistent with Today's "Desk list", editing's option A, alarms' option B and calendar's approved combined
prototype (https://claude.ai/artifact/XMHGfJQhyHry8dNQ4yjLfk).

## Context
- Read `.factory/features/android-calendar/` (spec AC-20 header, AC-21 nesting hint, settled, design),
  `android-gestures/` (drag design: option B insertion line, lifted row floats), ADRs 0043 and the calendar's ADR.
- Code: `android/app/src/main/java/dev/nacx/dayplan/today/` — `TodayScreen.kt` Header() :478 (Today control
  :566-576, ViewTab :596-600/:658), `DragLayer.kt` (DragState.target :73, HintTab :327), `Drops.kt`,
  `DropTarget.kt`, `WeekAgenda.kt`, `MonthGrid.kt`.
- The user's phone is a OnePlus Nord 4 (Android 16); 17+ paths on the AVD.
- Probably size medium → lean spec.

## Out of scope
The task detail (android-details), E2E encryption, cloud worker, widget.

First step: Run the spec phase.
