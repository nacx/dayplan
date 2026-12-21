<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.

# 37. The late-reminder hold: a core Syncer port, attempts that start after the hold

**Status:** accepted (2026-12-19); refines [0031](0031-reminders-across-devices.md) (when a late
reminder stops waiting), amends [0035](0035-sync-client.md) (the client's loop gains an attempt
input) and [0016](0016-pending-count-and-background-lifetime.md) (a second latest-value stream); refined by
[0042](0042-android-reminder-delivery.md): a phone without a running loop releases a hold with its own
bounded sync passes

**Context.** ADR 0031 holds a late reminder on a paired device "until the device has tried to sync
once, for at most 10 seconds". The scheduler lives in the core, which may not import the sync
client (ADR 0003), and the client is built after the core because it needs the core as its
replica. The client's stored progress can't say "an attempt finished": a cancelled pass and a
repeated failure leave no trace. A Mac that wakes from sleep has synced since launch already, so
"once since launch" would deliver a reminder that came due during the sleep without asking. The
core's `Clock` has only `Now`, and its loops sleep through `waitFor` on real timers.

**Decision.**
- **A core port, bound after construction.** `core.Syncer` has `Paired(ctx)` and `Attempt(ctx)`.
  `Service.UseSyncer` binds it once the client exists; nil means no hold. It is the core's first
  outside port beyond `Store` and `Clock`. `*syncclient.Client` implements it, and every
  composition with a sync client binds it (the Mac's `main`; Android in feature 12).
- **The trigger is an attempt that starts after the hold.** `Attempt` asks the client for a pass
  now and returns a channel closed when a pass numbered after the call finishes, with any outcome
  (success, offline, worker error, unauthorized). A pass already in flight may have pulled before
  the other device's consumption reached the worker, so it doesn't count. It covers launch and
  wake alike.
- **When no attempt can follow**, the channel closes at once: unpaired, or unauthorized. **Stopping
  the client releases nothing**: shutdown stops the reminder watcher before the client, and a
  release then could consume a reminder that no one shows.
- **`Attempt` ends a backoff wait.** The client's loop gains an `attempt` input beside `kick` that
  runs a pass now even while it waits to retry. The backoff's next delay is kept. Offline, that pass
  fails fast and releases the hold.
- **`HoldMax` (10 s) is a deadline on the core `Clock`**, checked on every wake. The scheduler
  sleeps to the earliest unheld reminder or the earliest hold deadline, never to a held reminder's
  past instant (which would make every wait the 1 ms minimum). When the attempt ends, a goroutine
  per hold batch kicks the scheduler. It ends with the scheduler run, so nothing outlives the
  watchers (ADR 0016).
- **Re-evaluation.** When a hold ends, the reminder is consumed and delivered, marked late, if it is
  still active and due at the same instant. Otherwise the sync brought news, and the hold is
  dropped:
  - consumed or cleared elsewhere, or its task finished or deleted: never delivered;
  - moved: due at its new instant.

  Fresh reminders are never held. The holds are in memory: when the last watcher leaves, the held
  reminders stay stored and are held again by the next watcher.
- **`WatchNextReminder`** is a latest-value stream (ADR 0016): the earliest active reminder, held and
  overdue ones at their own instant. It is refreshed wherever the scheduler is kicked (`apply`,
  `ApplyRemote`), so it needs no goroutine.
- **The core logs, narrowly.** `core.WithLogger` gives the scheduler a logger, discarding by default.
  It writes debug lines for a hold, its release (synced or timed out) and a drop (with the reason),
  with task IDs and never titles. Nothing else in the core logs.

**Alternatives.**
- *Hold until the first sync since launch:* misses sleep and wake.
- *The core reads the stored sync progress:* it can't tell an attempt that started after the hold,
  and misses cancelled passes and repeated failures.
- *`core.WithSyncer` as a `New` option:* needs a mutable forwarder in `main` and the test harness,
  because of the construction order.
- *The hold in the `notify` adapter:* Android's receiver would repeat it, and consumption has to
  wait too, which happens in the core.

**Consequences.**
- A late reminder on a paired device shows within about a second when the worker answers, and at
  most 10 s late otherwise.
- A short-lived reminder watcher (the Android receiver, feature 12) must watch for up to `HoldMax`,
  or re-arm only after a delay. A held reminder keeps `WatchNextReminder` in the past.
- Delivery, the hold and the next instant stay testable through the API on a fake clock with a
  fake `Syncer` (`harness.FakeSyncer`).
