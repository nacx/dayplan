# Reminders across devices (synced consumption, late-reminder hold, WatchNextReminder)
Source: ADR 0031 (`docs/adr/0031-reminders-across-devices.md`), mobile roadmap feature 8 · Size: medium · Format: lean

## Problem
With several replicas (ADR 0029), every device has its own core and reminder scheduler. A reminder
consumed on one device must not show later on another. A device that was quit or asleep must not
show a reminder hours late when another device already showed it. Android (feature 12) cannot keep
the core running, so it needs one value to set an OS alarm from: when the next reminder is due.

## Goals
- Consuming a due reminder stays a synced write. A device that learns a reminder was consumed
  elsewhere before its own time never shows it.
- On a device with a sync pairing, a **late** reminder (≥ 1 minute overdue when the scheduler finds
  it due) is held until a sync attempt finishes, at most 10 seconds. It is dropped if it was consumed
  elsewhere meanwhile. Fresh reminders are delivered at once.
- A new latest-value server stream, `WatchNextReminder`, gives the instant of the earliest active
  reminder, or none.
- Everything above stays testable through the API on a fake clock (ADR 0024).

## Non-goals
- Android alarms, notifications, permissions and the receiver (feature 12).
- Coordinating delivery between devices: the Mac and the phone may both show a reminder at the same
  moment (ADR 0031).
- Withdrawing a notification already shown on this device when another device consumes, snoozes or
  clears the reminder. Today's withdrawal (task deleted or done) is unchanged.
- Avoiding a late duplicate when neither device could sync (both offline).
- Any UI change in the Mac app.

## Behavior

**Terms.**
- **Active reminder:** a stored reminder whose task is live and not done (as today).
- **Due:** its instant ≤ now.
- **Late:** now − instant ≥ 1 minute when the scheduler finds it due (`Reminder.late`, as today).
- **Paired device:** the device has a sync pairing. It is either joined to a worker or the Mac hub
  (ADR 0036). An unpaired device behaves exactly as today.
- **Sync attempt:** one pass of the device's sync client. It **finishes** with any outcome: success,
  offline, worker error or unauthorized.

**Consumption (unchanged mechanism, now specified across devices).**
- While someone watches `WatchReminders`, each due active reminder is consumed at most once per
  device. Consuming writes the reminder register as absent (ADR 0029), which syncs like any change
  and is not an undo step.
- When a device learns, through sync, that a reminder was consumed or cleared, it never delivers it.
  When it learns that a reminder was moved to a later instant, it delivers it at the new instant only.
- Every device delivers the reminders it knows at their instant. A reminder set on another device
  is delivered here at its time, once it has synced.

**Late-reminder hold (paired devices only).**
- When the scheduler finds a due active reminder that is late, it doesn't consume it yet. The
  reminder is **held**, and the device starts a sync attempt at once.
- The hold ends at the first of:
  - a sync attempt that **started after the reminder was held** finishes, with any outcome;
  - **10 seconds** pass on the device's clock since the reminder was held.
- When the hold ends, the reminder is re-evaluated:
  - still active and due: it is consumed and delivered, marked late;
  - consumed or cleared elsewhere, or its task is done or deleted: it is never delivered;
  - moved to a future instant: it is delivered at that instant, following the normal rules.
- Held reminders don't delay anything else. Fresh (not late) reminders that come due during a hold
  are delivered at once. Several late reminders found together share one hold.
- A held reminder is not consumed. If every watcher leaves during a hold, the reminder stays stored.
  The next watcher finds it due again and holds it again.
- With no pairing there is no hold: late reminders are delivered at once, as today.

**`WatchNextReminder`** is a server stream with an empty request. Each message optionally carries the
instant of the earliest active reminder. It follows the latest-value pattern (ADR 0016, as
`WatchPendingCount`):
- the current value comes first;
- a message is sent only when the value changes;
- a slow reader skips to the latest value and is never aborted;
- it works whether or not anyone watches `WatchReminders`.

The instant may be in the past (an overdue reminder nobody consumed yet, or a held one). The message
has no instant when there is no active reminder. The value changes on any change that affects it:
- set, snooze or clear;
- consumption;
- task done, undone, deleted or restored;
- undo and redo;
- a change arriving through sync.

**Docs.** Comments that say a consumed reminder's row is "removed" (e.g. the `WatchReminders` proto
doc) are corrected to say it is consumed as a synced write.

**Observability.** Debug-level log lines, with no reminder titles:
- a reminder is held;
- a hold is released, with the reason: sync finished or timed out;
- a held reminder is dropped because it was consumed, cleared or moved elsewhere.

## Acceptance criteria

- **AC-1** Consumption syncs and suppresses delivery elsewhere.
  Given two paired replicas A and B that both know a task with a reminder at T.
  When A, watched, consumes it at T, and A's changes reach B before B's watcher reaches T.
  Then B never delivers that reminder, even after its clock passes T, and B lists the task with no reminder.
- **AC-2** A remote snooze moves the delivery.
  Given replicas A and B both know a reminder at T.
  When A sets it to T+10m and the change reaches B before T.
  Then B delivers nothing at T and delivers it once at T+10m.
- **AC-3** A remote clear cancels delivery.
  Given replicas A and B both know a reminder at T.
  When A clears it and the change reaches B before T.
  Then B never delivers it.
- **AC-4** A reminder set on another device is delivered locally.
  Given replica B is watching reminders.
  When A sets a reminder at T and the change reaches B before T.
  Then B delivers it once at T, not late.
- **AC-5** Both devices deliver at the same moment.
  Given replicas A and B both know a reminder at T and both watch reminders, with no sync between them.
  When both clocks reach T.
  Then each delivers it once.
- **AC-6** A fresh reminder on a paired device is delivered at once.
  Given a paired device watching reminders, with no sync attempt finishing.
  When a reminder comes due and is less than 1 minute overdue.
  Then it is delivered immediately, without waiting for a sync attempt.
- **AC-7** A late reminder waits for a sync attempt.
  Given a paired device with a stored reminder at T, and its clock at T+5m when a watcher starts.
  When no sync attempt has finished yet.
  Then the reminder is not delivered and still stored, and a sync attempt has been started.
  When a sync attempt that started after that moment finishes without news about the reminder.
  Then it is delivered once, marked late, and consumed.
- **AC-8** A late reminder consumed elsewhere is dropped.
  Given a paired device B holding a late reminder that replica A already consumed.
  When B's sync attempt finishes and brings A's consumption.
  Then B never delivers it.
- **AC-9** A failed sync attempt releases the hold.
  Given a paired device holding a late reminder.
  When a sync attempt finishes with an error (offline, worker error or unauthorized).
  Then the reminder is delivered at once, marked late.
- **AC-10** The hold lasts at most 10 seconds.
  Given a paired device holding a late reminder, and no sync attempt finishing.
  When its clock advances 10 seconds past the moment the reminder was held.
  Then the reminder is delivered, marked late. It is not delivered before those 10 seconds.
- **AC-11** An attempt that started before the hold doesn't release it.
  Given a paired device with a sync attempt in progress.
  When a late reminder is held and that earlier attempt then finishes.
  Then the reminder is still held until a later attempt finishes or 10 seconds pass.
- **AC-12** A reminder late after sleep or wake is held too.
  Given a paired device that has already completed sync attempts since launch.
  When its clock jumps so that a stored reminder is ≥ 1 minute overdue, as after sleep.
  Then that reminder is held as in AC-7, not delivered at once.
- **AC-13** A fresh reminder isn't blocked by a hold.
  Given a paired device holding a late reminder.
  When another reminder comes due, fresh.
  Then the fresh one is delivered at once and the late one stays held.
- **AC-14** A reminder moved later during a hold waits for its new time.
  Given a paired device holding a late reminder.
  When the sync attempt brings a change moving it to a future instant.
  Then nothing is delivered now, and it is delivered once at the new instant.
- **AC-15** Unpaired devices don't hold.
  Given an unpaired device with a reminder 5 minutes overdue.
  When a watcher starts.
  Then it is delivered at once, marked late, as today.
- **AC-16** A held reminder survives the watcher leaving.
  Given a paired device holding a late reminder.
  When every reminder watcher disconnects and a new one connects later.
  Then the reminder is still stored and not lost, and it goes through the hold again before it is delivered.
- **AC-17** `WatchNextReminder` reports the earliest active reminder first.
  Given reminders at T1 < T2 on live, open tasks, and a reminder at T0 < T1 on a done task.
  When a client calls `WatchNextReminder`.
  Then the first message carries T1.
- **AC-18** `WatchNextReminder` reports none.
  Given no active reminder.
  When a client calls `WatchNextReminder`.
  Then the first message carries no instant.
- **AC-19** `WatchNextReminder` follows local changes.
  Given a watcher of `WatchNextReminder`.
  When a reminder is set earlier than the current value, the earliest one is cleared, its task is
  completed, that completion is undone, or the earliest reminder is consumed.
  Then a message with the new earliest instant (or none) follows each change.
- **AC-20** `WatchNextReminder` follows remote changes.
  Given a watcher of `WatchNextReminder` on replica B.
  When a change from A sets, moves, clears or consumes the earliest reminder and is applied on B.
  Then B's stream sends the new value.
- **AC-21** `WatchNextReminder` is a latest-value stream.
  Given a watcher that doesn't read while the value changes several times.
  When it reads again.
  Then it gets the latest value, and the stream is not aborted.
  When a change leaves the value the same (e.g. a reminder set later than the earliest).
  Then no message is sent.
- **AC-22** `WatchNextReminder` works without a reminder watcher.
  Given nobody watches `WatchReminders` and an active reminder at T is overdue.
  When a client calls `WatchNextReminder`.
  Then it carries T, in the past, because the reminder was not consumed.

## Edge cases & errors
- A watcher falling behind on `WatchReminders` is aborted as today; held reminders aren't affected (unchanged; AC-16 covers loss).
- A sync attempt cancelled at shutdown doesn't count as finished; the 10 s cap still applies (AC-10).
- A task done or deleted during a hold → not delivered (AC-8's re-evaluation; covered by the "task done or deleted" rule, tested with AC-8/AC-14 variants at the designer's discretion).
- A clock jump backwards (the reminder is no longer due during a hold) → re-evaluated as not due; delivered at its instant. Out of scope to test beyond AC-14's rule.
- Two offline devices both deliver late: accepted (non-goal).
- Undo of a consumption: consumption is not an undo step (unchanged).

## Open questions
None.
