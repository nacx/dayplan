# Handoff: android-gestures

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 14 of the mobile roadmap, "Drag & drop, swipe". Earlier features deferred these here:
- **Reorder by drag** (android-editing: "Reorder deferred to feature 14 (drag)"). Ranks stay in the core (ADR 0028:
  no product rule in Kotlin): the drop calls the planner's move/reorder RPC, the Kotlin overlay predicts the
  position until the `WatchDay` view catches up (ADR 0039/0041 pending-write pattern). Check what the desktop
  allows when dragging (reorder only, or also nesting/un-nesting subtasks, moving between groups such as carried
  over vs today) and let the spec decide what the phone supports.
- **Swipe actions on rows** (e.g. complete, delete with the existing 8 s Undo snackbar, or move to tomorrow) — spec
  decides which, consistent with android-editing's tap-to-cycle status and action sheet.
- **Day navigation** (android-today: "navigation comes with gestures/calendar"): Today only so far. Spec decides
  whether this feature adds previous/next day (swipe between days and/or buttons, back to today) or leaves all
  navigation to the calendar (15). Other days need core day views (WatchDay for another date) — check the API.
- Gesture conflicts: vertical scroll, horizontal swipe, long-press (opens the action sheet today), drag handle vs
  long-press-to-drag, system back gesture at the screen edges, the docked "New task" bar.
- "Never wait" tenet and android-today's scroll budget (benchmark build, ≤ 3% janky on the AVD, ≤ 1% on a phone);
  haptics; TalkBack: every gesture needs an accessible alternative (custom accessibility actions, e.g. move up/down).

## UI design rule (user preference)
UI-visible: present **3 visual design options in an interactive HTML prototype** (phone-sized, with working
drag/swipe if feasible) and let the user pick before the design gate. Stay consistent with Today's "Desk list",
android-editing's option A (docked bar, Material sheet, snackbar) and android-alarms' option B (card note).

## Context
- Read `.factory/features/android-today/`, `android-editing/`, `android-alarms/` (settled, design), ADRs 0014,
  0028, 0039, 0041, 0042, and the desktop UI's drag/drop code in ui/ for behaviour parity (not look).
- The user's phone is a OnePlus Nord 4 (Android 16); 17+ paths on the AVD.

## Out of scope
Calendar / month view and picking arbitrary dates (15), detail views — notes, links, subtasks editing, series,
setting reminders, rename (16), widget (17).

First step: Run the spec phase.
