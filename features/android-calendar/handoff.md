# Handoff: android-calendar

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 15 of the mobile roadmap, "Calendar": the phone's counterpart of the desktop calendar. android-gestures
added day paging on the date header (swipe, ‹ ›, Today pill) and `WatchDayRequest.day`; picking an arbitrary date
and seeing more than one day was left to this feature.
- Check what the desktop calendar shows (ui/: views and periods — week/month, what each day cell shows: counts,
  done/pending, carry-over, series occurrences, reminders) and let the spec decide what the phone supports and how
  it is reached (e.g. tapping the date header opens a month grid; tapping a day shows it in Today's list).
- Reads come from core views (ADR 0039: screens read core views; no product rule in Kotlin). A period summary may
  need a core view/RPC (check existing calendar RPCs the desktop uses before adding any).
- Editing on other days already works (gestures settled: other days fully editable). Spec decides whether the
  calendar itself allows anything beyond navigation (e.g. dragging a task onto another day).
- "Never wait" tenet and budgets as Today (a changed view shows ≤ 100 ms; ≤ 3% janky on the AVD); TalkBack.

## Small fixes to include (user request, from the Nord 4)
1. **Header date is cut off.** In Today's header, the "Today" pill (shown when away from today) overlaps the date
   label and partially hides it. The date must always be fully readable at the phone's width and font scale; the
   pill, ‹ › and the sync glyph must fit without covering it (ellipsize/shorter format/second line — design decides,
   consistent with gestures' option A header). Add an AC with a device test at a narrow width and large font scale.
2. **Nesting hint is invisible while dragging.** When dragging a row onto another row's right side to make it a
   subtask, the "Subtask of …" chip that explains the nest (gestures design, option B) is hidden — likely under
   the floating lifted row/finger — so it's unclear what the drop will do. It must be visible for the whole time the
   nest zone is active (e.g. placed away from the finger/lifted row, or on the lifted row itself). Add an AC and a
   device test that the hint is displayed and not covered.

## UI design rule (user preference)
UI-visible: present **3 visual design options in an interactive HTML prototype** (phone-sized), including the
header fix and the nesting hint, and let the user pick before the design gate. Stay consistent with Today's
"Desk list", editing's option A, alarms' option B and gestures' header (option A) / drag (option B).

## Context
- Read `.factory/features/android-gestures/` (settled, design), `android-today/`, `android-editing/`, ADRs 0039,
  0041, 0043, and the desktop calendar code in ui/ for behaviour parity (not look).
- The user's phone is a OnePlus Nord 4 (Android 16); 17+ paths on the AVD.

## Out of scope
Detail views — notes, links, subtask editing, series, setting reminders, rename (16). (No widget: dropped from the roadmap by the user.)

First step: Run the spec phase.
