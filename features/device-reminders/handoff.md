# Handoff: device-reminders

**Mode:** lean (user: all mobile features run lean). **Target branch:** `mobile` (PR targets `mobile`).

## Source
Feature 8 of the mobile/sync roadmap, the last of the sync foundation. Implements the core/desktop side of
ADR 0031 (accepted; amends ADR 0024 and 0016):

- **Every device notifies on its own.** No delivery coordination; Mac and phone may both show a reminder at the
  same moment (accepted).
- **Consumption is a synced write.** Consuming a due reminder writes the `reminder` group with `present = false`
  (check what sync-store #66 already does here — it may already tombstone on consume); it syncs like any change;
  a device that learns a reminder was consumed elsewhere before its own time never shows it (remote
  `present=false` must cancel local scheduling/delivery — verify against apply-remote #68).
- **Late reminders wait for one sync.** On a device that has a sync pairing, a reminder ≥ 1 minute overdue (app
  was quit, Mac slept) is held until the device has tried to sync once, at most 10 s; dropped if consumed
  elsewhere meanwhile. Fresh reminders are delivered at once. Devices without sync behave as today.
- **`WatchNextReminder`**: new latest-value server stream (ADR 0016 pattern): the instant of the earliest active
  reminder, or none; updates on any reminder change, local or remote. Android (feature 12) drives one exact OS
  alarm from it; here it lands in the API with tests (and the Mac may ignore it).
- Delivery, lateness, consumption and the hold stay testable through the API on a fake clock (ADR 0024).

## Context
- The sync client (#71, ADR 0035) exposes status / "has tried to sync once since start" — the hold needs a
  signal like "first sync attempt finished (ok or failed) since launch/wake"; design decides the seam (core must
  not import the sync adapter: a port or a callback wired in main).
- Mac hub (#72, ADR 0036): the Mac is often the hub; its own sync attempt is local and fast.
- Existing reminder implementation: ADR 0024, `WatchReminders`, `SetReminder`/`ClearReminder`, snooze.
- API change: buf breaking runs against `mobile`; additive only.

## Out of scope
Android alarms/notifications/permissions (feature 12), Android receiver consuming via WatchReminders (12).

First step: Run the spec phase.
