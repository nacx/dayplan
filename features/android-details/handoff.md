# Handoff: android-details

**PAUSED (2026-12-22):** split at spec. The three polish items moved to `android-polish`, which ships first.
Resume this feature after android-polish merges into `mobile`: sync the base first (`factory.py sync android-details --ff`;
nothing is committed here yet), re-read android-polish's merged changes (header, drag layer), then continue the spec.
Four interview answers are in `settled.md` (tap opens the detail incl. the sheet's actions; notes and repeat at desktop parity).
The "Polish to include" section below is now android-polish's scope, not this feature's.

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 16 of the mobile roadmap, "Notes, links, subtasks, series" — the last Android feature (the widget was
dropped by the user). Earlier features deferred to it:
- **Detail view of a task** (android-today: "nothing expands (detail is feature 16)"): read and edit notes, links
  (task↔task links / blocked-by), subtasks (add, rename, complete, reorder within the detail), series (recurring:
  create, change cadence, stop), **reminders** (set, change, clear — android-alarms only delivers them), and
  **rename** (android-editing: "Rename deferred to feature 16").
- How the detail opens (tap on a row currently does what? check android-editing/gestures: tap = action sheet;
  long-press = drag) and whether it's a full screen, a bottom sheet or an inline expansion is a spec/design choice.
- All rules stay in the core (ADR 0028); writes through the planner API with the Kotlin pending-write overlay
  (ADRs 0039/0041); check the desktop detail UI in ui/ for behaviour parity (not look). Reminder permission flow
  from android-alarms (POST_NOTIFICATIONS asked in the foreground) now has a natural trigger: setting a reminder.

## Polish to include (user request, after using android-calendar on the Nord 4)
The user wants **several design alternatives** for each of these in the prototype, not one fix:
1. **"Today" button too big.** It makes the header wrap onto multiple lines; the user dislikes that. Alternatives
   should include a smaller pill, an icon-only control, and moving it up next to the sync glyph — the header must
   stay on its current line count whatever day/week/month is shown. AC + device test at narrow width / large font.
2. **Drag & drop: can't see where the task lands.** The lifted row covers the target, whether dropping onto a day in
   the calendar (week sections / month cells), nesting as a subtask, or reordering between rows. Redesign the drag
   so the landing spot is always visible (ideas to explore: offset the lifted row away from the finger, shrink it to
   a compact chip while dragging, a persistent target label at a fixed place, auto-scroll margins, haptic tick per
   target change). Cover all three drop kinds; keep android-calendar's nesting tab only if it still fits. ACs +
   device tests that the drop target indicator is displayed and not covered by the lifted row.
3. **Day/Week switch.** The user isn't fully satisfied with calendar's "Day · Week" text tabs (option B). Show
   alternatives (e.g. segmented control, header dropdown, icon toggle, swipe/pinch, placing it in the header row).

## UI design rule (user preference)
UI-visible: present **3+ visual design options in an interactive HTML prototype** (phone-sized, drag working in
the prototype) for the detail view and for each polish item above, and let the user pick (mixing is fine, as in
calendar) before the design gate. Stay consistent with Today's "Desk list", editing's option A, alarms' option B
and calendar's approved combined prototype (https://claude.ai/artifact/XMHGfJQhyHry8dNQ4yjLfk).

## Context
- Read `.factory/features/android-calendar/`, `android-gestures/`, `android-editing/`, `android-alarms/`,
  `android-today/` (settled, design), ADRs 0014, 0025, 0028, 0039, 0041–0043 and the calendar's ADR, and the
  desktop task detail code in ui/.
- This feature is large; the spec may propose splitting (e.g. polish first) — ask the user rather than deciding.
- The user's phone is a OnePlus Nord 4 (Android 16); 17+ paths on the AVD.

## Out of scope
End-to-end encryption (17), cloud worker (18). No widget.

First step: Run the spec phase.
