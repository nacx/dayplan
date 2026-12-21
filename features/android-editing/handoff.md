# Handoff: android-editing

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 12 of the mobile roadmap: make the Today screen editable on the phone. android-today listed these as its
non-goals for this feature: **adding, completing, status changes, reorder, priority, delete, undo**.

- Every write goes through the core's planner API over the bridge (ADR 0028: no product rule in Kotlin). Ranks,
  undo, carry-over, completed-today etc. stay in the core.
- Optimistic overlay: ADR 0039 says the Kotlin store holds only pending writes (ADR 0014's port, client IDs),
  shown until a `WatchDay` view at or past the write arrives; intent writes keep the notice on failure.
- Undo: per-device undo from device-undo (#69) — check what it settled (undo only the device's own writes).
- Writes must trigger sync "a couple of seconds after local writes" (android-sync's SyncDriver already has the
  trigger; wire it, don't re-implement).
- "Never wait" tenet: no spinners, no main-thread core calls; keep android-today's AVD budgets.
- TalkBack accessible, like android-today.
- Reorder: spec decides how without drag (drag & swipe are feature 14) — e.g. move up/down actions, or defer
  reorder to 14 entirely. Ask the user.

## UI design rule (user preference)
UI-visible (add-task entry, row actions, status/priority pickers, undo affordance): present **3 visual design
options in an interactive HTML prototype** (phone-sized) and let the user pick before the design gate. Stay
consistent with android-today's option A "Desk list" (https://claude.ai/artifact/3VQB3tnhZvHCSuSDbFASSW) and
android-sync's corner glyph + sync page.

## Context
- Read `.factory/features/android-today/` and `android-sync/` (settled, design), `device-undo/` settled, ADRs 0014,
  0028, 0038, 0039, 0040, and the desktop UI's editing flows (ui/) for parity of behaviour, not of look.
- The user's phone is a OnePlus Nord 4 (Android 16); the 17+ paths are checked on the AVD.

## Out of scope
Drag & drop and swipe (14), day navigation/calendar (14/15), detail views — notes, links, subtasks, series,
reminders (16; reminder alarms 13), widget (17).

First step: Run the spec phase.
