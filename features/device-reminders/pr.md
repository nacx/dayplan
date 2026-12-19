## Summary

With several devices syncing, a reminder consumed on the phone could still show on the Mac hours later, when the Mac woke up or relaunched. Android, which can't keep the core running, also had no single value to set an OS alarm from. On a device with a sync pairing, a reminder found a minute or more late now waits for one sync attempt (at most 10 s), so a reminder already handled elsewhere is dropped. A new stream reports when the next reminder is due.

**How:**
- The core gains a `Syncer` port (`Paired`, `Attempt`), bound after construction with `UseSyncer` because the sync client needs the core first. The scheduler holds a late reminder until a sync pass *started after the hold* finishes, with any outcome, or until `HoldMax` passes on the core clock. It then delivers the reminder, or drops it if it was consumed, cleared, finished or moved elsewhere. Reminders that just came due are never held. The scheduler sleeps to a hold's deadline, never to the held reminder's past time.
- The sync client implements the port. It numbers its passes, and `Attempt` runs a pass now, even during a backoff wait. Waiters are released at once only when no pass can follow (unpaired or unauthorized), never on Stop. Shutdown stops reminder delivery before the client, so releasing on Stop could consume a reminder that is never shown.
- `WatchNextReminder` is a new latest-value server stream, modelled on `WatchPendingCount`. It carries the instant of the earliest active reminder, or none, and updates on any local or remote change. The core gains an injected debug logger for the hold's log lines (task IDs only, no titles).
- Consuming a reminder was already a synced write. This adds cross-device tests for it and corrects the docs that still said the reminder row is removed. ADR 0037; ADRs 0024, 0031 and 0035 amended.

## Review

1 review round; 4 findings raised, 0 fixed, 4 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1 | Traced every AC through the scheduler, sync-client pass numbering, the stream and the wiring, including lock order and the shutdown edge cases | 0 / 2 / 0 |
| Security | Opus 5.5 | 1 | The new RPC's exposure (local API only), peer-driven reminder changes, the backoff bypass, logs | 0 / 0 / 0 |
| API design | Opus 5.5 | 1 | `WatchNextReminder` and the doc changes: buf lint, format and breaking, consistency with `WatchPendingCount` | 0 / 2 / 0 |

### Verdict: **DONE** (round 1, Opus 5.5)

> All 22 acceptance criteria, the docs requirement and the three log lines are met and traced through the code. No blocking or major finding remains. The red checks are a load-sensitive sync-client test that fails the same way on the base commit, and `@perf` e2e specs that CI excludes.

<details><summary>Deferred items (4)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | The `WatchReminders` doc says other devices "never show" a consumed reminder, but two devices watching at the same moment both show it | Double display is accepted (ADR 0031); qualify the wording at the next proto change |
| minor | Ambiguous wording for when the hold is released | Reword to "a sync attempt started after the hold finishes" at the next proto change |
| minor | The "hold released" debug line can carry an empty reason after a backward clock change | Rare, debug-only; delivery is correct |
| minor | The "a pass already running doesn't count" rule is unit-tested on the pass counter, not through a real pass | Covered from the core side by the AC-11 acceptance test |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/crossdevice_test.go#L27) | A reminder consumed on one device is never shown on another that synced before its time |
| [AC-2](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/crossdevice_test.go#L50) | A reminder moved later on another device is shown only at its new time |
| [AC-3](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/crossdevice_test.go#L72) | A reminder cleared on another device is never shown |
| [AC-4](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/crossdevice_test.go#L91) | A reminder set on another device is shown here once, on time |
| [AC-5](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/crossdevice_test.go#L109) | Two unsynced devices both show a reminder at its time |
| [AC-6](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L34) | A reminder that just came due is shown at once on a paired device |
| [AC-7](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L52) | A late reminder waits, unconsumed, for a sync attempt, then is shown marked late ([with the real client](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/desktop_test.go#L34)) |
| [AC-8](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L75) | A late reminder consumed elsewhere is dropped when the sync brings it ([with the real client](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/desktop_test.go#L79)) |
| [AC-9](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L127) | A failed sync attempt (offline, unauthorized) releases the hold ([with the real client](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/desktop_test.go#L108)) |
| [AC-10](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L145) | The hold lasts at most 10 seconds |
| [AC-11](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L174) | An attempt that started before the hold doesn't release it |
| [AC-12](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L201) | A reminder that became late during sleep is held too |
| [AC-13](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L227) | A fresh reminder is shown while a late one is held |
| [AC-14](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L247) | A reminder moved later during a hold is shown at its new time |
| [AC-15](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L278) | Unpaired devices never hold |
| [AC-16](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/hold_test.go#L312) | A held reminder survives every watcher leaving and is held again |
| [AC-17](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L27) | `WatchNextReminder` first reports the earliest active reminder |
| [AC-18](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L42) | It reports none when there is no active reminder |
| [AC-19](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L56) | It follows set, clear, complete, undo and consumption |
| [AC-20](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L88) | It follows changes from another device |
| [AC-21](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L124) | A slow reader gets the latest value and is never aborted; no message when the value doesn't change |
| [AC-22](https://github.com/nacx/dayplan/blob/334eb002f78d77e7a2394048fcf2366f8e518028/test/acceptance/device-reminders/next_test.go#L191) | It works with nobody watching reminders, reporting an overdue one in the past |

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
